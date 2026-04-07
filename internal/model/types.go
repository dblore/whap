package model

import "fmt"

type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityError
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "INFO"
	case SeverityWarning:
		return "WARNING"
	case SeverityError:
		return "ERROR"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

type LogLine struct {
	Number int
	Text   string
}

type LogChunk struct {
	Lines      []LogLine
	StartLine  int
	EndLine    int
	SourceName string
}

// LineDisplayMode controls how many matched lines are shown for a finding.
type LineDisplayMode int

const (
	LineDisplaySample LineDisplayMode = iota // up to 5 unique-text examples (default)
	LineDisplayUnique                        // all unique-text lines
	LineDisplayAll                           // every occurrence, no dedup
)

type Finding struct {
	Severity    Severity
	Title       string
	Description string
	Lines       []LogLine
	Suggestion  string
	Rule        string
	// OccurrenceCount is the total number of log lines that matched this rule
	// across all chunks of the file.
	OccurrenceCount int
	// MatchedLineNumbers holds every line number that matched this rule within
	// a chunk. Used by the dedup layer to union across chunks and produce an
	// accurate whole-file OccurrenceCount without double-counting overlap lines.
	MatchedLineNumbers []int
	// LineDisplay records which display mode was used to populate Lines.
	LineDisplay LineDisplayMode
}

func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s", f.Severity, f.Title)
}
