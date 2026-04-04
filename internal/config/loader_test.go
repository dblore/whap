package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dblore/whap/internal/rules"
)

func TestLoad_ValidFile(t *testing.T) {
	content := []byte(`
disable:
  - some_rule
rules:
  - name: custom_test
    pattern: "custom error"
    severity: warning
    title: Custom Test
    description: A custom test rule.
    suggestion: Do something.
`)
	path := writeTempFile(t, content)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if len(cfg.Disable) != 1 || cfg.Disable[0] != "some_rule" {
		t.Errorf("Disable = %v, want [some_rule]", cfg.Disable)
	}
	if len(cfg.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(cfg.Rules))
	}
	if cfg.Rules[0].Name != "custom_test" {
		t.Errorf("rule Name = %q, want %q", cfg.Rules[0].Name, "custom_test")
	}
	if cfg.Rules[0].Severity != rules.SevWarning {
		t.Errorf("rule Severity = %d, want SevWarning (%d)", cfg.Rules[0].Severity, rules.SevWarning)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/rules.yaml")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoad_MissingRuleName(t *testing.T) {
	content := []byte(`
rules:
  - pattern: "error"
    severity: error
`)
	path := writeTempFile(t, content)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for rule with missing name, got nil")
	}
}

func TestLoad_InvalidRegex(t *testing.T) {
	content := []byte(`
rules:
  - name: bad
    pattern: "["
    severity: error
`)
	path := writeTempFile(t, content)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestLoad_BadSeverity(t *testing.T) {
	content := []byte(`
rules:
  - name: bad_sev
    pattern: "error"
    severity: catastrophic
`)
	path := writeTempFile(t, content)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for unknown severity, got nil")
	}
}

func TestLoad_EmptyRulesSection(t *testing.T) {
	content := []byte(`
disable:
  - old_rule
`)
	path := writeTempFile(t, content)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if len(cfg.Rules) != 0 {
		t.Errorf("expected 0 rules, got %d", len(cfg.Rules))
	}
	if len(cfg.Disable) != 1 {
		t.Errorf("expected 1 disable entry, got %d", len(cfg.Disable))
	}
}

// writeTempFile writes content to a temp file and returns the path.
func writeTempFile(t *testing.T, content []byte) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}
