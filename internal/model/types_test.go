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
