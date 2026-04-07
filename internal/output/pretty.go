package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/dblore/whap/internal/model"
)

const (
	reset    = "\033[0m"
	bold     = "\033[1m"
	dim      = "\033[2m"
	red      = "\033[31m"
	yellow   = "\033[33m"
	cyan     = "\033[36m"
	white    = "\033[37m"
	bgRed    = "\033[41m"
	bgYellow = "\033[43m"
)

type Pretty struct {
	w          io.Writer
	color      bool
	noTruncate bool
}

func NewPretty(w io.Writer, color bool, noTruncate bool) *Pretty {
	return &Pretty{w: w, color: color, noTruncate: noTruncate}
}

func (p *Pretty) Render(findings []model.Finding, source string, totalLines int) {
	if len(findings) == 0 {
		p.printf("\n%s No issues found in %d lines from %s.%s\n\n",
			p.c(cyan+bold), totalLines, source, p.c(reset))
		return
	}

	p.printf("\n%s whap %s — analyzed %d lines from %s%s\n",
		p.c(bold), p.c(reset+dim), totalLines, source, p.c(reset))
	p.printf("%s\n", strings.Repeat("─", 60))

	counts := map[model.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}

	parts := []string{}
	if c := counts[model.SeverityCritical]; c > 0 {
		parts = append(parts, fmt.Sprintf("%s%d critical%s", p.c(bgRed+white+bold), c, p.c(reset)))
	}
	if c := counts[model.SeverityError]; c > 0 {
		parts = append(parts, fmt.Sprintf("%s%d errors%s", p.c(red+bold), c, p.c(reset)))
	}
	if c := counts[model.SeverityWarning]; c > 0 {
		parts = append(parts, fmt.Sprintf("%s%d warnings%s", p.c(yellow), c, p.c(reset)))
	}
	if c := counts[model.SeverityInfo]; c > 0 {
		parts = append(parts, fmt.Sprintf("%s%d info%s", p.c(cyan), c, p.c(reset)))
	}
	p.printf("  Found %s\n\n", strings.Join(parts, ", "))

	for i, f := range findings {
		p.renderFinding(i+1, f)
	}
}

func (p *Pretty) renderFinding(num int, f model.Finding) {
	var badge string
	switch f.Severity {
	case model.SeverityCritical:
		badge = p.c(bgRed+white+bold) + " CRITICAL " + p.c(reset)
	case model.SeverityError:
		badge = p.c(red+bold) + " ERROR " + p.c(reset)
	case model.SeverityWarning:
		badge = p.c(yellow+bold) + " WARNING " + p.c(reset)
	case model.SeverityInfo:
		badge = p.c(cyan) + " INFO " + p.c(reset)
	}

	p.printf("  %s%d.%s %s %s%s%s\n", p.c(dim), num, p.c(reset), badge, p.c(bold), f.Title, p.c(reset))
	p.printf("     %s\n", f.Description)
	if f.OccurrenceCount > 1 {
		switch f.LineDisplay {
		case model.LineDisplayAll:
			p.printf("     %s%d occurrences across the file — all lines shown below%s\n", p.c(dim), f.OccurrenceCount, p.c(reset))
		case model.LineDisplayUnique:
			p.printf("     %s%d occurrences across the file — all unique lines shown below%s\n", p.c(dim), f.OccurrenceCount, p.c(reset))
		default:
			p.printf("     %s%d occurrences across the file — showing 5 examples below%s\n", p.c(dim), f.OccurrenceCount, p.c(reset))
		}
	}

	if len(f.Lines) > 0 {
		p.printf("     %sMatched lines:%s\n", p.c(dim), p.c(reset))
		for _, line := range f.Lines {
			text := line.Text
			if !p.noTruncate && len(text) > 120 {
				text = text[:117] + "..."
			}
			p.printf("     %s%4d │%s %s\n", p.c(dim), line.Number, p.c(reset), text)
		}
	}

	if f.Suggestion != "" {
		p.printf("     %s→ %s%s\n", p.c(cyan), f.Suggestion, p.c(reset))
	}

	p.printf("\n")
}

func (p *Pretty) printf(format string, args ...interface{}) {
	fmt.Fprintf(p.w, format, args...)
}

func (p *Pretty) c(code string) string {
	if p.color {
		return code
	}
	return ""
}
