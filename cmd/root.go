package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/dblore/whap/internal/analyzer"
	"github.com/dblore/whap/internal/chunk"
	"github.com/dblore/whap/internal/config"
	"github.com/dblore/whap/internal/input"
	"github.com/dblore/whap/internal/model"
	"github.com/dblore/whap/internal/output"
	"github.com/dblore/whap/internal/rules"
)

var (
	filePath  string
	rulesPath string
	backend   string
	chunkSize int
	noColor   bool
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "whap [flags]",
		Short: "whap — what happened? Analyze logs and find issues.",
		Long: `whap analyzes log output and surfaces issues, errors, and anomalies.

Pipe log data to whap or point it at a file:

  kubectl logs my-pod | whap
  whap --file /var/log/syslog
  journalctl -u nginx | whap`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          runAnalyze,
	}

	rootCmd.Flags().StringVarP(&filePath, "file", "f", "", "path to a log file to analyze")
	rootCmd.Flags().StringVarP(&rulesPath, "rules", "r", "", "path to a custom rules YAML file (default: ~/.config/whap/rules.yaml if it exists)")
	rootCmd.Flags().StringVarP(&backend, "backend", "b", "rules", "analysis backend to use (rules)")
	rootCmd.Flags().IntVarP(&chunkSize, "chunk-size", "c", chunk.DefaultChunkSize, "number of lines per analysis chunk")
	rootCmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored output")

	return rootCmd
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	var reader *input.Reader
	var err error

	if filePath != "" {
		reader, err = input.NewFromFile(filePath)
	} else {
		reader, err = input.NewFromStdin()
	}
	if err != nil {
		return err
	}

	lines, err := reader.ReadAll()
	if err != nil {
		return err
	}

	chunker := chunk.New(chunkSize, chunk.DefaultOverlap)
	chunks := chunker.Chunk(lines, reader.SourceName())

	extraPatterns, disableList, err := loadConfig()
	if err != nil {
		return err
	}

	var a analyzer.Analyzer
	switch backend {
	case "rules":
		a = analyzer.NewRulesAnalyzer(extraPatterns, disableList)
	default:
		return fmt.Errorf("unknown backend %q (available: rules)", backend)
	}

	// Deduplicate findings across chunks by rule+title.
	var allFindings []model.Finding
	seen := make(map[string]bool)

	for _, ch := range chunks {
		findings, err := a.Analyze(ctx, ch)
		if err != nil {
			return fmt.Errorf("analysis failed on lines %d-%d: %w", ch.StartLine, ch.EndLine, err)
		}
		for _, f := range findings {
			key := f.Rule + ":" + f.Title
			if !seen[key] {
				seen[key] = true
				allFindings = append(allFindings, f)
			}
		}
	}

	useColor := !noColor && isTerminal()
	printer := output.NewPretty(os.Stdout, useColor)
	printer.Render(allFindings, reader.SourceName(), len(lines))

	for _, f := range allFindings {
		if f.Severity >= model.SeverityError {
			os.Exit(1)
		}
	}

	return nil
}

func loadConfig() ([]rules.Pattern, []string, error) {
	path := rulesPath
	if path == "" {
		def := config.DefaultPath()
		if def == "" {
			return nil, nil, nil
		}
		if _, err := os.Stat(def); os.IsNotExist(err) {
			return nil, nil, nil
		}
		path = def
	}

	cfg, err := config.Load(path)
	if err != nil {
		return nil, nil, err
	}

	return cfg.Rules, cfg.Disable, nil
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
