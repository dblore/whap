package analyzer

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/dblore/whap/internal/model"
	"github.com/dblore/whap/internal/rules"
)

// makeChunk builds a LogChunk from a slice of text lines, numbered from 1.
func makeChunk(texts []string) model.LogChunk {
	lines := make([]model.LogLine, len(texts))
	for i, t := range texts {
		lines[i] = model.LogLine{Number: i + 1, Text: t}
	}
	return model.LogChunk{Lines: lines, StartLine: 1, EndLine: len(lines), SourceName: "test"}
}

// customRule builds a single rules.Pattern with a compiled regex.
func customRule(name, pattern, title string, sev int) rules.Pattern {
	p := rules.Pattern{
		Name:     name,
		Severity: sev,
		Title:    title,
	}
	var err error
	// compile via ParsePatterns to use the same path
	yaml := fmt.Sprintf("rules:\n  - name: %s\n    pattern: %q\n    title: %s\n", name, pattern, title)
	parsed, err := rules.ParsePatterns([]byte(yaml))
	if err != nil {
		panic(err)
	}
	p = parsed[0]
	return p
}

func TestRulesAnalyzer_PatternMatchFires(t *testing.T) {
	pat := customRule("oom", "OOM", "OOM Killed", rules.SevCritical)
	a := &RulesAnalyzer{patterns: []rules.Pattern{pat}}
	chunk := makeChunk([]string{"kernel: OOM killer invoked", "normal line"})
	findings, err := a.Analyze(context.Background(), chunk)
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	found := false
	for _, f := range findings {
		if f.Rule == "oom" {
			found = true
		}
	}
	if !found {
		t.Error("expected finding for rule 'oom', got none")
	}
}

func TestRulesAnalyzer_DisableListSuppressesRule(t *testing.T) {
	// Use a known builtin rule name that should always exist.
	builtins := rules.BuiltinPatterns()
	if len(builtins) == 0 {
		t.Skip("no builtin patterns available")
	}
	targetName := builtins[0].Name
	a := NewRulesAnalyzer(nil, []string{targetName})
	for _, p := range a.patterns {
		if p.Name == targetName {
			t.Errorf("disabled rule %q is still present in analyzer patterns", targetName)
		}
	}
}

func TestRulesAnalyzer_ExtraPatternsAppended(t *testing.T) {
	extra := customRule("my_custom", "MYCUSTOM", "My Custom Rule", rules.SevWarning)
	a := NewRulesAnalyzer([]rules.Pattern{extra}, nil)
	found := false
	for _, p := range a.patterns {
		if p.Name == "my_custom" {
			found = true
		}
	}
	if !found {
		t.Error("extra pattern 'my_custom' not found in analyzer patterns")
	}
}

func TestCheckErrorRate_Zero(t *testing.T) {
	a := &RulesAnalyzer{}
	chunk := makeChunk([]string{"INFO all good", "DEBUG fine"})
	findings := a.checkErrorRate(chunk)
	for _, f := range findings {
		if f.Rule == "error_rate" {
			t.Errorf("unexpected error_rate finding at 0%% errors: %v", f)
		}
	}
}

func TestCheckErrorRate_ElevatedOver10(t *testing.T) {
	// 2 errors out of 10 lines = 20% → elevated warning
	lines := []string{
		"[ERROR] something failed",
		"[ERROR] another failure",
		"INFO fine", "INFO fine", "INFO fine",
		"INFO fine", "INFO fine", "INFO fine",
		"INFO fine", "INFO fine",
	}
	a := &RulesAnalyzer{}
	chunk := makeChunk(lines)
	findings := a.checkErrorRate(chunk)
	found := false
	for _, f := range findings {
		if f.Rule == "error_rate" && f.Severity == model.SeverityWarning {
			found = true
		}
	}
	if !found {
		t.Error("expected elevated error rate warning finding")
	}
}

func TestCheckErrorRate_HighOver25(t *testing.T) {
	// 3 errors out of 10 lines = 30% → high error finding
	lines := []string{
		"[ERROR] a", "[ERROR] b", "[ERROR] c",
		"INFO x", "INFO x", "INFO x", "INFO x",
		"INFO x", "INFO x", "INFO x",
	}
	a := &RulesAnalyzer{}
	chunk := makeChunk(lines)
	findings := a.checkErrorRate(chunk)
	found := false
	for _, f := range findings {
		if f.Rule == "error_rate" && f.Severity == model.SeverityError {
			found = true
		}
	}
	if !found {
		t.Error("expected high error rate (error severity) finding")
	}
}

func TestCheckRepeatedLines_BelowThreshold(t *testing.T) {
	// 9 identical lines — should NOT fire
	lines := make([]string, 9)
	for i := range lines {
		lines[i] = "heartbeat ok"
	}
	a := &RulesAnalyzer{}
	chunk := makeChunk(lines)
	findings := a.checkRepeatedLines(chunk)
	for _, f := range findings {
		if f.Rule == "repeated_line" {
			t.Error("unexpected repeated_line finding for 9 occurrences")
		}
	}
}

func TestCheckRepeatedLines_AtThreshold(t *testing.T) {
	// 10 identical lines — should fire
	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "heartbeat ok"
	}
	a := &RulesAnalyzer{}
	chunk := makeChunk(lines)
	findings := a.checkRepeatedLines(chunk)
	found := false
	for _, f := range findings {
		if f.Rule == "repeated_line" {
			found = true
		}
	}
	if !found {
		t.Error("expected repeated_line finding for 10 identical lines")
	}
}

func TestCheckUnmatched_Fires(t *testing.T) {
	a := &RulesAnalyzer{} // no patterns → nothing matched
	chunk := makeChunk([]string{"some unexpected exception here"})
	findings := a.checkUnmatched(chunk, map[int]bool{})
	found := false
	for _, f := range findings {
		if f.Rule == "unmatched" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'unmatched' finding for error-like line with no matching rule")
	}
}

func TestCheckUnmatched_DoesNotFire(t *testing.T) {
	a := &RulesAnalyzer{}
	chunk := makeChunk([]string{"all systems nominal"})
	findings := a.checkUnmatched(chunk, map[int]bool{})
	for _, f := range findings {
		if f.Rule == "unmatched" {
			t.Error("unexpected 'unmatched' finding for non-error-like line")
		}
	}
}

func TestAnalyze_FindingsSortedBySeverity(t *testing.T) {
	warn := customRule("warn_rule", "WARN_KEYWORD", "Warning Thing", rules.SevWarning)
	crit := customRule("crit_rule", "CRIT_KEYWORD", "Critical Thing", rules.SevCritical)
	a := &RulesAnalyzer{patterns: []rules.Pattern{warn, crit}}
	chunk := makeChunk([]string{"WARN_KEYWORD here", "CRIT_KEYWORD here"})
	findings, err := a.Analyze(context.Background(), chunk)
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	// First finding must have >= severity of second
	for i := 1; i < len(findings); i++ {
		if findings[i-1].Severity < findings[i].Severity {
			t.Errorf("findings not sorted by severity: findings[%d].Severity=%v < findings[%d].Severity=%v",
				i-1, findings[i-1].Severity, i, findings[i].Severity)
		}
	}
}

func TestAnalyze_MatchedLineNumbersPopulated(t *testing.T) {
	pat := customRule("conn_refused", "connection refused", "Connection Refused", rules.SevError)
	a := &RulesAnalyzer{patterns: []rules.Pattern{pat}}
	chunk := makeChunk([]string{
		"connection refused to postgres",
		"everything is fine",
		"connection refused to redis",
	})
	findings, err := a.Analyze(context.Background(), chunk)
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	var f *model.Finding
	for i := range findings {
		if findings[i].Rule == "conn_refused" {
			f = &findings[i]
			break
		}
	}
	if f == nil {
		t.Fatal("expected finding for rule 'conn_refused', got none")
	}
	if len(f.MatchedLineNumbers) != 2 {
		t.Errorf("MatchedLineNumbers len = %d, want 2", len(f.MatchedLineNumbers))
	}
	// Lines 1 and 3 should be recorded (1-indexed from makeChunk).
	want := map[int]bool{1: true, 3: true}
	for _, n := range f.MatchedLineNumbers {
		if !want[n] {
			t.Errorf("unexpected line number %d in MatchedLineNumbers", n)
		}
	}
}

func TestAnalyze_MultipleMatchesSetsAllLines(t *testing.T) {
	pat := customRule("conn_refused", "connection refused", "Connection Refused", rules.SevError)
	a := &RulesAnalyzer{patterns: []rules.Pattern{pat}}
	// 7 matching lines — all should be in Lines (capping happens in root.go, not here).
	lines := make([]string, 7)
	for i := range lines {
		lines[i] = fmt.Sprintf("connection refused to host%d", i)
	}
	chunk := makeChunk(lines)
	findings, err := a.Analyze(context.Background(), chunk)
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	var f *model.Finding
	for i := range findings {
		if findings[i].Rule == "conn_refused" {
			f = &findings[i]
			break
		}
	}
	if f == nil {
		t.Fatal("expected finding for rule 'conn_refused', got none")
	}
	if len(f.Lines) != 7 {
		t.Errorf("Lines len = %d, want 7 (capping should not happen in analyzer)", len(f.Lines))
	}
	if len(f.MatchedLineNumbers) != 7 {
		t.Errorf("MatchedLineNumbers len = %d, want 7", len(f.MatchedLineNumbers))
	}
}

func TestName(t *testing.T) {
	a := NewRulesAnalyzer(nil, nil)
	if a.Name() != "rules" {
		t.Errorf("Name() = %q, want %q", a.Name(), "rules")
	}
}

func TestTruncate(t *testing.T) {
	s := strings.Repeat("a", 100)
	got := truncate(s, 80)
	if len(got) != 80 {
		t.Errorf("truncate length = %d, want 80", len(got))
	}
	if !strings.HasSuffix(got, "...") {
		t.Error("truncated string should end with '...'")
	}
	short := "hello"
	if truncate(short, 80) != short {
		t.Error("truncate should not modify strings shorter than max")
	}
}
