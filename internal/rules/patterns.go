package rules

import (
	_ "embed"
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

//go:embed builtin.yaml
var builtinYAML []byte

type Pattern struct {
	Name        string
	Regex       *regexp.Regexp
	Severity    int
	Title       string
	Description string
	Suggestion  string
}

const (
	SevInfo     = 0
	SevWarning  = 1
	SevError    = 2
	SevCritical = 3
)

type ruleEntry struct {
	Name        string `yaml:"name"`
	Pattern     string `yaml:"pattern"`
	Severity    string `yaml:"severity"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Suggestion  string `yaml:"suggestion"`
}

type ruleFile struct {
	Rules []ruleEntry `yaml:"rules"`
}

func BuiltinPatterns() []Pattern {
	patterns, err := parseYAML(builtinYAML)
	if err != nil {
		// builtin.yaml is embedded at compile time; a parse error is a bug.
		panic(fmt.Sprintf("whap: failed to parse builtin rules: %v", err))
	}
	return patterns
}

func ParsePatterns(data []byte) ([]Pattern, error) {
	return parseYAML(data)
}

func parseYAML(data []byte) ([]Pattern, error) {
	var f ruleFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}

	patterns := make([]Pattern, 0, len(f.Rules))
	for _, r := range f.Rules {
		if r.Name == "" {
			return nil, fmt.Errorf("a rule is missing required field 'name'")
		}
		if r.Pattern == "" {
			return nil, fmt.Errorf("rule %q is missing required field 'pattern'", r.Name)
		}

		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("rule %q has invalid pattern: %w", r.Name, err)
		}

		sev, err := parseSeverity(r.Severity)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.Name, err)
		}

		patterns = append(patterns, Pattern{
			Name:        r.Name,
			Regex:       re,
			Severity:    sev,
			Title:       r.Title,
			Description: r.Description,
			Suggestion:  r.Suggestion,
		})
	}
	return patterns, nil
}

func parseSeverity(s string) (int, error) {
	switch s {
	case "critical":
		return SevCritical, nil
	case "error", "":
		return SevError, nil
	case "warning":
		return SevWarning, nil
	case "info":
		return SevInfo, nil
	default:
		return 0, fmt.Errorf("unrecognised severity %q (valid: critical, error, warning, info)", s)
	}
}
