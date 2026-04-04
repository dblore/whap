package rules

import (
	"testing"
)

func TestParsePatterns_Valid(t *testing.T) {
	yaml := []byte(`
rules:
  - name: test_rule
    pattern: "error"
    severity: error
    title: Test Error
    description: A test error rule.
    suggestion: Fix it.
`)
	patterns, err := ParsePatterns(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(patterns) != 1 {
		t.Fatalf("expected 1 pattern, got %d", len(patterns))
	}
	p := patterns[0]
	if p.Name != "test_rule" {
		t.Errorf("Name = %q, want %q", p.Name, "test_rule")
	}
	if p.Severity != SevError {
		t.Errorf("Severity = %d, want SevError (%d)", p.Severity, SevError)
	}
	if p.Title != "Test Error" {
		t.Errorf("Title = %q, want %q", p.Title, "Test Error")
	}
}

func TestParsePatterns_EmptySeverityDefaultsToError(t *testing.T) {
	yaml := []byte(`
rules:
  - name: no_sev
    pattern: "panic"
    title: No Severity
`)
	patterns, err := ParsePatterns(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if patterns[0].Severity != SevError {
		t.Errorf("expected SevError for empty severity, got %d", patterns[0].Severity)
	}
}

func TestParsePatterns_MissingName(t *testing.T) {
	yaml := []byte(`
rules:
  - pattern: "error"
    severity: error
`)
	_, err := ParsePatterns(yaml)
	if err == nil {
		t.Fatal("expected error for missing name, got nil")
	}
}

func TestParsePatterns_MissingPattern(t *testing.T) {
	yaml := []byte(`
rules:
  - name: no_pattern
    severity: error
`)
	_, err := ParsePatterns(yaml)
	if err == nil {
		t.Fatal("expected error for missing pattern, got nil")
	}
}

func TestParsePatterns_InvalidRegex(t *testing.T) {
	yaml := []byte(`
rules:
  - name: bad_regex
    pattern: "["
    severity: error
`)
	_, err := ParsePatterns(yaml)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestParsePatterns_UnknownSeverity(t *testing.T) {
	yaml := []byte(`
rules:
  - name: bad_sev
    pattern: "error"
    severity: catastrophic
`)
	_, err := ParsePatterns(yaml)
	if err == nil {
		t.Fatal("expected error for unknown severity, got nil")
	}
}

func TestBuiltinPatterns_LoadsWithoutPanic(t *testing.T) {
	var patterns []Pattern
	// Should not panic.
	patterns = BuiltinPatterns()
	if len(patterns) == 0 {
		t.Error("expected at least one builtin pattern, got 0")
	}
}

func TestBuiltinPatterns_AllNamesUnique(t *testing.T) {
	patterns := BuiltinPatterns()
	seen := make(map[string]bool, len(patterns))
	for _, p := range patterns {
		if seen[p.Name] {
			t.Errorf("duplicate builtin rule name: %q", p.Name)
		}
		seen[p.Name] = true
	}
}

func TestParseSeverityAllValues(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"info", SevInfo},
		{"warning", SevWarning},
		{"error", SevError},
		{"critical", SevCritical},
		{"", SevError}, // empty defaults to error
	}
	for _, tc := range cases {
		got, err := parseSeverity(tc.in)
		if err != nil {
			t.Errorf("parseSeverity(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("parseSeverity(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	_, err := parseSeverity("bogus")
	if err == nil {
		t.Error("parseSeverity(\"bogus\") expected error, got nil")
	}
}
