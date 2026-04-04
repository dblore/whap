package chunk

import (
	"testing"

	"github.com/dblore/whap/internal/model"
)

func makeLines(n int) []model.LogLine {
	lines := make([]model.LogLine, n)
	for i := range lines {
		lines[i] = model.LogLine{Number: i + 1, Text: "line"}
	}
	return lines
}

func TestChunkEmptyInput(t *testing.T) {
	c := New(200, 10)
	chunks := c.Chunk(nil, "test")
	if chunks != nil {
		t.Errorf("expected nil for empty input, got %v", chunks)
	}
}

func TestChunkSmallerThanChunkSize(t *testing.T) {
	lines := makeLines(50)
	c := New(200, 10)
	chunks := c.Chunk(lines, "src")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if len(chunks[0].Lines) != 50 {
		t.Errorf("expected 50 lines in chunk, got %d", len(chunks[0].Lines))
	}
	if chunks[0].StartLine != 1 || chunks[0].EndLine != 50 {
		t.Errorf("unexpected StartLine/EndLine: %d/%d", chunks[0].StartLine, chunks[0].EndLine)
	}
	if chunks[0].SourceName != "src" {
		t.Errorf("unexpected SourceName: %q", chunks[0].SourceName)
	}
}

func TestChunkExactChunkSize(t *testing.T) {
	lines := makeLines(200)
	c := New(200, 10)
	chunks := c.Chunk(lines, "src")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk for exactly chunkSize lines, got %d", len(chunks))
	}
	if len(chunks[0].Lines) != 200 {
		t.Errorf("expected 200 lines, got %d", len(chunks[0].Lines))
	}
}

func TestChunkMultipleChunksWithOverlap(t *testing.T) {
	// 300 lines, chunkSize=200, overlap=10 → step=190
	// chunk 0: lines 0..199, chunk 1: lines 190..299
	lines := makeLines(300)
	c := New(200, 10)
	chunks := c.Chunk(lines, "src")
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if len(chunks[0].Lines) != 200 {
		t.Errorf("chunk 0: expected 200 lines, got %d", len(chunks[0].Lines))
	}
	if len(chunks[1].Lines) != 110 {
		t.Errorf("chunk 1: expected 110 lines, got %d", len(chunks[1].Lines))
	}
	// Overlap: last 10 lines of chunk 0 are first 10 of chunk 1 by line number
	last10 := chunks[0].Lines[190:]
	first10 := chunks[1].Lines[:10]
	for i := 0; i < 10; i++ {
		if last10[i].Number != first10[i].Number {
			t.Errorf("overlap mismatch at index %d: chunk0 line %d vs chunk1 line %d",
				i, last10[i].Number, first10[i].Number)
		}
	}
}

func TestChunkBadArgsClampedToDefaults(t *testing.T) {
	// chunkSize<=0 → DefaultChunkSize; overlap<0 → DefaultOverlap
	c := New(0, -1)
	if c.chunkSize != DefaultChunkSize {
		t.Errorf("expected chunkSize=%d, got %d", DefaultChunkSize, c.chunkSize)
	}
	if c.overlap != DefaultOverlap {
		t.Errorf("expected overlap=%d, got %d", DefaultOverlap, c.overlap)
	}
}

func TestChunkOverlapGEChunkSizeClamped(t *testing.T) {
	// overlap >= chunkSize → overlap = chunkSize/10
	c := New(100, 100)
	if c.overlap != 10 {
		t.Errorf("expected overlap clamped to 10, got %d", c.overlap)
	}
}
