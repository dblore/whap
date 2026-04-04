package analyzer

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/dblore/whap/internal/model"
	"github.com/dblore/whap/internal/rules"
)

// Broad catch-all for lines that look like errors but didn't match a specific rule.
var errorLike = regexp.MustCompile(`(?i)(error|exception|fail(ed|ure)?|fatal|critical|panic|abort|crash|traceback|segfault)`)

type RulesAnalyzer struct {
	patterns []rules.Pattern
}

func NewRulesAnalyzer(extra []rules.Pattern, disable []string) *RulesAnalyzer {
	disableSet := make(map[string]bool, len(disable))
	for _, name := range disable {
		disableSet[name] = true
	}

	var patterns []rules.Pattern
	for _, p := range rules.BuiltinPatterns() {
		if !disableSet[p.Name] {
			patterns = append(patterns, p)
		}
	}
	patterns = append(patterns, extra...)

	return &RulesAnalyzer{patterns: patterns}
}

func (r *RulesAnalyzer) Name() string {
	return "rules"
}

func (r *RulesAnalyzer) Analyze(_ context.Context, chunk model.LogChunk) ([]model.Finding, error) {
	var findings []model.Finding

	// Group matches by rule to avoid reporting the same pattern per line.
	type ruleMatch struct {
		pattern rules.Pattern
		lines   []model.LogLine
	}
	matches := make(map[string]*ruleMatch)
	matchedLines := make(map[int]bool) // line numbers covered by a specific rule

	for _, line := range chunk.Lines {
		for _, p := range r.patterns {
			if p.Regex.MatchString(line.Text) {
				m, ok := matches[p.Name]
				if !ok {
					m = &ruleMatch{pattern: p}
					matches[p.Name] = m
				}
				m.lines = append(m.lines, line)
				matchedLines[line.Number] = true
			}
		}
	}

	for _, m := range matches {
		exampleLines := m.lines
		if len(exampleLines) > 5 {
			exampleLines = exampleLines[:5]
		}

		desc := m.pattern.Description
		if len(m.lines) > 1 {
			desc += fmt.Sprintf(" (found %d occurrences)", len(m.lines))
		}

		findings = append(findings, model.Finding{
			Severity:    model.Severity(m.pattern.Severity),
			Title:       m.pattern.Title,
			Description: desc,
			Lines:       exampleLines,
			Suggestion:  m.pattern.Suggestion,
			Rule:        m.pattern.Name,
		})
	}

	findings = append(findings, r.checkErrorRate(chunk)...)
	findings = append(findings, r.checkUnmatched(chunk, matchedLines)...)
	findings = append(findings, r.checkRepeatedLines(chunk)...)

	sort.Slice(findings, func(i, j int) bool {
		return findings[i].Severity > findings[j].Severity
	})

	return findings, nil
}

// checkUnmatched surfaces lines that look like errors but weren't caught by any specific rule.
// Capped at 10 examples to avoid overwhelming output for noisy logs.
func (r *RulesAnalyzer) checkUnmatched(chunk model.LogChunk, matchedLines map[int]bool) []model.Finding {
	var unmatched []model.LogLine
	for _, line := range chunk.Lines {
		if !matchedLines[line.Number] && errorLike.MatchString(line.Text) {
			unmatched = append(unmatched, line)
		}
	}
	if len(unmatched) == 0 {
		return nil
	}

	examples := unmatched
	if len(examples) > 10 {
		examples = examples[:10]
	}

	desc := fmt.Sprintf("%d line(s) contain error-like keywords but didn't match any specific rule.", len(unmatched))
	if len(unmatched) > 10 {
		desc += fmt.Sprintf(" Showing first 10 of %d.", len(unmatched))
	}

	return []model.Finding{{
		Severity:    model.SeverityWarning,
		Title:       "Unrecognised Error-like Lines",
		Description: desc,
		Lines:       examples,
		Suggestion:  "Review these lines manually — they may indicate an issue not covered by the built-in rules.",
		Rule:        "unmatched",
	}}
}

// checkRepeatedLines flags any line that appears 10 or more times, as repetition
// usually indicates a process stuck in a loop regardless of the content.
func (r *RulesAnalyzer) checkRepeatedLines(chunk model.LogChunk) []model.Finding {
	counts := make(map[string][]model.LogLine)
	for _, line := range chunk.Lines {
		// Normalise whitespace so minor formatting differences don't prevent grouping.
		key := strings.Join(strings.Fields(line.Text), " ")
		counts[key] = append(counts[key], line)
	}

	var findings []model.Finding
	for _, lines := range counts {
		if len(lines) < 10 {
			continue
		}
		examples := lines
		if len(examples) > 3 {
			examples = examples[:3]
		}
		findings = append(findings, model.Finding{
			Severity:    model.SeverityWarning,
			Title:       "Repeated Line",
			Description: fmt.Sprintf("The same line appeared %d times: %q", len(lines), truncate(lines[0].Text, 80)),
			Lines:       examples,
			Suggestion:  "Repeated identical lines often indicate a retry loop, a stuck process, or a misconfigured log statement.",
			Rule:        "repeated_line",
		})
	}
	return findings
}

func (r *RulesAnalyzer) checkErrorRate(chunk model.LogChunk) []model.Finding {
	var findings []model.Finding
	total := len(chunk.Lines)
	if total == 0 {
		return nil
	}

	errorCount := 0
	warnCount := 0

	for _, line := range chunk.Lines {
		upper := strings.ToUpper(line.Text)
		if containsLogLevel(upper, "ERROR", "FATAL", "CRIT") {
			errorCount++
		} else if containsLogLevel(upper, "WARN", "WARNING") {
			warnCount++
		}
	}

	errorPct := float64(errorCount) / float64(total) * 100
	warnPct := float64(warnCount) / float64(total) * 100

	if errorPct > 25 {
		findings = append(findings, model.Finding{
			Severity:    model.SeverityError,
			Title:       "High Error Rate",
			Description: fmt.Sprintf("%.0f%% of log lines (%d/%d) are at ERROR level or above.", errorPct, errorCount, total),
			Suggestion:  "This indicates a systemic issue. Focus on the earliest errors to find the root cause - later errors are often cascading failures.",
			Rule:        "error_rate",
		})
	} else if errorPct > 10 {
		findings = append(findings, model.Finding{
			Severity:    model.SeverityWarning,
			Title:       "Elevated Error Rate",
			Description: fmt.Sprintf("%.0f%% of log lines (%d/%d) are at ERROR level or above.", errorPct, errorCount, total),
			Suggestion:  "Review the error messages for common patterns or a shared root cause.",
			Rule:        "error_rate",
		})
	}

	if warnPct > 40 {
		findings = append(findings, model.Finding{
			Severity:    model.SeverityWarning,
			Title:       "High Warning Rate",
			Description: fmt.Sprintf("%.0f%% of log lines (%d/%d) are at WARNING level.", warnPct, warnCount, total),
			Suggestion:  "Investigate whether these warnings indicate a degraded state that could escalate.",
			Rule:        "warning_rate",
		})
	}

	return findings
}

// containsLogLevel matches common log-level formatting patterns (e.g. [ERROR],
// level=ERROR, ERROR:) to avoid false positives from the word appearing in messages.
func containsLogLevel(upper string, levels ...string) bool {
	for _, level := range levels {
		if strings.Contains(upper, "["+level+"]") ||
			strings.Contains(upper, "LEVEL="+level) ||
			strings.Contains(upper, level+":") ||
			strings.Contains(upper, "|"+level+"|") ||
			strings.Contains(upper, " "+level+" ") {
			return true
		}
	}
	return false
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
