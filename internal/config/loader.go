package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dblore/whap/internal/rules"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Disable []string `yaml:"disable"`
	Rules   []rules.Pattern
}

type configFile struct {
	Disable []string        `yaml:"disable"`
	Rules   []ruleEntryYAML `yaml:"rules"`
}

type ruleEntryYAML struct {
	Name        string `yaml:"name"`
	Pattern     string `yaml:"pattern"`
	Severity    string `yaml:"severity"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Suggestion  string `yaml:"suggestion"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read rules file %q: %w", path, err)
	}
	return parse(data)
}

func DefaultPath() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "whap", "rules.yaml")
	}
	return ""
}

func parse(data []byte) (*Config, error) {
	var f configFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}

	// Re-marshal just the rules section so rules.ParsePatterns handles
	// validation and regex compilation in one place.
	rulesOnly, err := yaml.Marshal(map[string]any{"rules": f.Rules})
	if err != nil {
		return nil, err
	}

	patterns, err := rules.ParsePatterns(rulesOnly)
	if err != nil {
		return nil, err
	}

	return &Config{
		Disable: f.Disable,
		Rules:   patterns,
	}, nil
}
