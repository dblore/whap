package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dblore/whap/internal/analyzer"
	"github.com/dblore/whap/internal/chunk"
	"github.com/dblore/whap/internal/config"
	"github.com/dblore/whap/internal/input"
	"github.com/dblore/whap/internal/model"
	"github.com/dblore/whap/internal/output"
	"github.com/dblore/whap/internal/rules"
	"github.com/spf13/cobra"
)

var (
	filePath        string
	rulesPath       string
	noColor         bool
	noTruncate      bool
	showUniqueLines bool
	showAllLines    bool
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
	rootCmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.Flags().BoolVar(&noTruncate, "no-truncate", false, "show full matched log lines without truncating at 120 characters")
	rootCmd.Flags().BoolVar(&showUniqueLines, "show-unique-lines", false, "show all unique matched lines for each finding instead of up to 5 examples")
	rootCmd.Flags().BoolVar(&showAllLines, "show-all-lines", false, "show every matched line for each finding including duplicates")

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

	chunker := chunk.New(chunk.DefaultChunkSize, chunk.DefaultOverlap)
	chunks := chunker.Chunk(lines, reader.SourceName())

	extraPatterns, disableList, err := loadConfig()
	if err != nil {
		return err
	}

	a := analyzer.NewRulesAnalyzer(extraPatterns, disableList)

	// Deduplicate findings across chunks by rule+title, accumulating the total
	// occurrence count so the renderer can show the real whole-file total.
	// We track matched line numbers and union them across chunks to avoid
	// double-counting lines that fall in the overlap between adjacent chunks.
	// We also accumulate matched lines in two forms:
	//   allLines  — unique by normalised text (for default and --show-unique-lines)
	//   rawLines  — unique by line number only (for --show-all-lines)
	var allFindings []model.Finding
	seenIdx := make(map[string]int)                   // key -> index into allFindings
	seenLines := make(map[string]map[int]struct{})    // key -> set of matched line numbers
	seenTexts := make(map[string]map[string]struct{}) // key -> set of seen normalised line texts
	allLines := make(map[string][]model.LogLine)      // key -> unique-text example lines
	rawLines := make(map[string][]model.LogLine)      // key -> all lines, deduped by line number only
	seenRawNums := make(map[string]map[int]struct{})  // key -> line numbers already in rawLines

	for _, ch := range chunks {
		findings, err := a.Analyze(ctx, ch)
		if err != nil {
			return fmt.Errorf("analysis failed on lines %d-%d: %w", ch.StartLine, ch.EndLine, err)
		}
		for _, f := range findings {
			key := f.Rule + ":" + f.Title
			if _, exists := seenIdx[key]; !exists {
				seenIdx[key] = len(allFindings)
				lineSet := make(map[int]struct{}, len(f.MatchedLineNumbers))
				for _, n := range f.MatchedLineNumbers {
					lineSet[n] = struct{}{}
				}
				seenLines[key] = lineSet
				seenTexts[key] = make(map[string]struct{})
				seenRawNums[key] = make(map[int]struct{})
				allLines[key] = nil
				rawLines[key] = nil
				f.OccurrenceCount = len(lineSet)
				f.Lines = nil
				allFindings = append(allFindings, f)
			} else {
				lineSet := seenLines[key]
				for _, n := range f.MatchedLineNumbers {
					lineSet[n] = struct{}{}
				}
				allFindings[seenIdx[key]].OccurrenceCount = len(lineSet)
			}
			// Accumulate unique-text example lines across chunks.
			textSet := seenTexts[key]
			for _, l := range f.Lines {
				norm := strings.Join(strings.Fields(l.Text), " ")
				if _, seen := textSet[norm]; !seen {
					textSet[norm] = struct{}{}
					allLines[key] = append(allLines[key], l)
				}
			}
			// Accumulate all lines deduped only by line number.
			numSet := seenRawNums[key]
			for _, l := range f.Lines {
				if _, seen := numSet[l.Number]; !seen {
					numSet[l.Number] = struct{}{}
					rawLines[key] = append(rawLines[key], l)
				}
			}
		}
	}

	// Apply the appropriate set of example lines to each finding.
	for i, f := range allFindings {
		key := f.Rule + ":" + f.Title
		var examples []model.LogLine
		var mode model.LineDisplayMode
		if showAllLines {
			examples = rawLines[key]
			mode = model.LineDisplayAll
		} else if showUniqueLines {
			examples = allLines[key]
			mode = model.LineDisplayUnique
		} else {
			examples = allLines[key]
			if len(examples) > 5 {
				examples = examples[:5]
			}
			mode = model.LineDisplaySample
		}
		allFindings[i].Lines = examples
		allFindings[i].LineDisplay = mode
	}

	useColor := !noColor && isTerminal()
	printer := output.NewPretty(os.Stdout, useColor, noTruncate)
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
