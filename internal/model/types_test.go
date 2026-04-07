package model

import (
	"testing"
)

func TestSeverityString(t *testing.T) {
	cases := []struct {
		sev  Severity
		want string
	}{
		{SeverityInfo, "INFO"},
		{SeverityWarning, "WARNING"},
		{SeverityError, "ERROR"},
		{SeverityCritical, "CRITICAL"},
		{Severity(99), "UNKNOWN"},
	}
	for _, tc := range cases {
		if got := tc.sev.String(); got != tc.want {
			t.Errorf("Severity(%d).String() = %q, want %q", int(tc.sev), got, tc.want)
		}
	}
}

func TestFindingString(t *testing.T) {
	f := Finding{
		Severity: SeverityError,
		Title:    "Connection refused",
	}
	got := f.String()
	want := "[ERROR] Connection refused"
	if got != want {
		t.Errorf("Finding.String() = %q, want %q", got, want)
	}
}

func TestLineDisplayMode_ZeroValueIsSample(t *testing.T) {
	var mode LineDisplayMode
	if mode != LineDisplaySample {
		t.Errorf("zero value of LineDisplayMode = %d, want LineDisplaySample (%d)", mode, LineDisplaySample)
	}
}

func TestLineDisplayMode_ValuesAreDistinct(t *testing.T) {
	modes := []LineDisplayMode{LineDisplaySample, LineDisplayUnique, LineDisplayAll}
	seen := make(map[LineDisplayMode]bool)
	for _, m := range modes {
		if seen[m] {
			t.Errorf("LineDisplayMode value %d is not unique", m)
		}
		seen[m] = true
	}
}

func TestFindingStringCritical(t *testing.T) {
	f := Finding{
		Severity: SeverityCritical,
		Title:    "OOM Killed",
	}
	got := f.String()
	want := "[CRITICAL] OOM Killed"
	if got != want {
		t.Errorf("Finding.String() = %q, want %q", got, want)
	}
}
