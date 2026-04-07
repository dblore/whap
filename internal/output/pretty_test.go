package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dblore/whap/internal/model"
)

func TestRender_NoFindings(t *testing.T) {
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(nil, "test.log", 100)
	got := buf.String()
	if !strings.Contains(got, "No issues found") {
		t.Errorf("expected 'No issues found' in output, got: %q", got)
	}
	if !strings.Contains(got, "100") {
		t.Errorf("expected line count '100' in output, got: %q", got)
	}
	if !strings.Contains(got, "test.log") {
		t.Errorf("expected source name 'test.log' in output, got: %q", got)
	}
}

func TestRender_SeverityLabels(t *testing.T) {
	findings := []model.Finding{
		{Severity: model.SeverityCritical, Title: "Crit Finding", Description: "desc", Rule: "r1"},
		{Severity: model.SeverityError, Title: "Error Finding", Description: "desc", Rule: "r2"},
		{Severity: model.SeverityWarning, Title: "Warn Finding", Description: "desc", Rule: "r3"},
		{Severity: model.SeverityInfo, Title: "Info Finding", Description: "desc", Rule: "r4"},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false) // no color so we get plain text
	p.Render(findings, "src", 50)
	got := buf.String()

	for _, label := range []string{"CRITICAL", "ERROR", "WARNING", "INFO"} {
		if !strings.Contains(got, label) {
			t.Errorf("expected label %q in output, not found", label)
		}
	}
}

func TestRender_NoColor_StripsANSI(t *testing.T) {
	findings := []model.Finding{
		{Severity: model.SeverityError, Title: "Something broke", Description: "desc", Rule: "x"},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 10)
	got := buf.String()
	if strings.Contains(got, "\033[") {
		t.Error("no-color output still contains ANSI escape codes")
	}
}

func TestRender_WithColor_ContainsANSI(t *testing.T) {
	findings := []model.Finding{
		{Severity: model.SeverityError, Title: "Something broke", Description: "desc", Rule: "x"},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, true, false)
	p.Render(findings, "src", 10)
	got := buf.String()
	if !strings.Contains(got, "\033[") {
		t.Error("color output should contain ANSI escape codes")
	}
}

func TestRender_LineTruncationAt120(t *testing.T) {
	longLine := strings.Repeat("x", 130)
	findings := []model.Finding{
		{
			Severity:    model.SeverityWarning,
			Title:       "Long Line Test",
			Description: "desc",
			Rule:        "r",
			Lines: []model.LogLine{
				{Number: 1, Text: longLine},
			},
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 1)
	got := buf.String()
	// The rendered line should be truncated and end with "..."
	if !strings.Contains(got, "...") {
		t.Error("expected truncated line ending with '...'")
	}
	// The full 130-char string should not appear verbatim
	if strings.Contains(got, longLine) {
		t.Error("full long line should have been truncated")
	}
}

func TestRender_SuggestionRendered(t *testing.T) {
	findings := []model.Finding{
		{
			Severity:    model.SeverityInfo,
			Title:       "Test",
			Description: "desc",
			Rule:        "r",
			Suggestion:  "Do the thing",
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 5)
	if !strings.Contains(buf.String(), "Do the thing") {
		t.Error("expected suggestion text in output")
	}
}

func TestRender_NoTruncate_ShowsFullLine(t *testing.T) {
	longLine := strings.Repeat("x", 130)
	findings := []model.Finding{
		{
			Severity:    model.SeverityWarning,
			Title:       "Long Line Test",
			Description: "desc",
			Rule:        "r",
			Lines: []model.LogLine{
				{Number: 1, Text: longLine},
			},
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, true) // noTruncate=true
	p.Render(findings, "src", 1)
	got := buf.String()
	if !strings.Contains(got, longLine) {
		t.Error("expected full long line to appear when noTruncate=true")
	}
	if strings.Contains(got, "...") {
		t.Error("did not expect truncation ellipsis when noTruncate=true")
	}
}

func TestRender_OccurrenceLabel_Sample(t *testing.T) {
	findings := []model.Finding{
		{
			Severity:        model.SeverityError,
			Title:           "Test",
			Description:     "desc",
			Rule:            "r",
			OccurrenceCount: 20,
			LineDisplay:     model.LineDisplaySample,
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 100)
	got := buf.String()
	if !strings.Contains(got, "20 occurrences") {
		t.Errorf("expected '20 occurrences' in output, got: %q", got)
	}
	if !strings.Contains(got, "showing 5 examples") {
		t.Errorf("expected 'showing 5 examples' label for LineDisplaySample, got: %q", got)
	}
}

func TestRender_OccurrenceLabel_Unique(t *testing.T) {
	findings := []model.Finding{
		{
			Severity:        model.SeverityError,
			Title:           "Test",
			Description:     "desc",
			Rule:            "r",
			OccurrenceCount: 20,
			LineDisplay:     model.LineDisplayUnique,
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 100)
	got := buf.String()
	if !strings.Contains(got, "all unique lines") {
		t.Errorf("expected 'all unique lines' label for LineDisplayUnique, got: %q", got)
	}
}

func TestRender_OccurrenceLabel_All(t *testing.T) {
	findings := []model.Finding{
		{
			Severity:        model.SeverityError,
			Title:           "Test",
			Description:     "desc",
			Rule:            "r",
			OccurrenceCount: 20,
			LineDisplay:     model.LineDisplayAll,
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 100)
	got := buf.String()
	if !strings.Contains(got, "all lines shown") {
		t.Errorf("expected 'all lines shown' label for LineDisplayAll, got: %q", got)
	}
}

func TestRender_OccurrenceLabel_SingleOccurrence_Hidden(t *testing.T) {
	// OccurrenceCount of 1 (or 0) should not render any occurrence label.
	findings := []model.Finding{
		{
			Severity:        model.SeverityError,
			Title:           "Test",
			Description:     "desc",
			Rule:            "r",
			OccurrenceCount: 1,
		},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 10)
	got := buf.String()
	if strings.Contains(got, "occurrences") {
		t.Errorf("expected no occurrence label for single occurrence, got: %q", got)
	}
}

func TestRender_SummaryCountsCorrect(t *testing.T) {
	findings := []model.Finding{
		{Severity: model.SeverityError, Title: "e1", Description: "d", Rule: "r1"},
		{Severity: model.SeverityError, Title: "e2", Description: "d", Rule: "r2"},
		{Severity: model.SeverityWarning, Title: "w1", Description: "d", Rule: "r3"},
	}
	var buf bytes.Buffer
	p := NewPretty(&buf, false, false)
	p.Render(findings, "src", 20)
	got := buf.String()
	if !strings.Contains(got, "2 errors") {
		t.Errorf("expected '2 errors' in summary, got: %q", got)
	}
	if !strings.Contains(got, "1 warnings") {
		t.Errorf("expected '1 warnings' in summary, got: %q", got)
	}
}
