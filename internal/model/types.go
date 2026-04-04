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

type Finding struct {
	Severity    Severity
	Title       string
	Description string
	Lines       []LogLine
	Suggestion  string
	Rule        string
}

func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s", f.Severity, f.Title)
}
