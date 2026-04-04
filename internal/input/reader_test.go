package input

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewFromFile_HappyPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.log")
	content := "line one\nline two\nline three\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	r, err := NewFromFile(path)
	if err != nil {
		t.Fatalf("NewFromFile() unexpected error: %v", err)
	}
	if r.SourceName() != path {
		t.Errorf("SourceName() = %q, want %q", r.SourceName(), path)
	}

	lines, err := r.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll() unexpected error: %v", err)
	}
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if lines[0].Text != "line one" || lines[0].Number != 1 {
		t.Errorf("line 0 = {%d, %q}, want {1, %q}", lines[0].Number, lines[0].Text, "line one")
	}
	if lines[2].Text != "line three" || lines[2].Number != 3 {
		t.Errorf("line 2 = {%d, %q}, want {3, %q}", lines[2].Number, lines[2].Text, "line three")
	}
}

func TestNewFromFile_LineNumbersSequential(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nums.log")
	var content string
	for i := 0; i < 10; i++ {
		content += "entry\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	r, _ := NewFromFile(path)
	lines, err := r.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll() unexpected error: %v", err)
	}
	for i, l := range lines {
		if l.Number != i+1 {
			t.Errorf("lines[%d].Number = %d, want %d", i, l.Number, i+1)
		}
	}
}

func TestNewFromFile_MissingFile(t *testing.T) {
	_, err := NewFromFile("/nonexistent/missing.log")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestReadAll_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.log")
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	r, err := NewFromFile(path)
	if err != nil {
		t.Fatalf("NewFromFile() unexpected error: %v", err)
	}
	_, err = r.ReadAll()
	if err == nil {
		t.Fatal("expected error for empty file, got nil")
	}
}
