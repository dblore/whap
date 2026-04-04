package chunk

import (
	"github.com/dblore/whap/internal/model"
)

const (
	DefaultChunkSize = 200
	DefaultOverlap   = 10
)

type Chunker struct {
	chunkSize int
	overlap   int
}

func New(chunkSize, overlap int) *Chunker {
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
	}
	if overlap < 0 {
		overlap = DefaultOverlap
	}
	if overlap >= chunkSize {
		overlap = chunkSize / 10
	}
	return &Chunker{
		chunkSize: chunkSize,
		overlap:   overlap,
	}
}

func (c *Chunker) Chunk(lines []model.LogLine, sourceName string) []model.LogChunk {
	if len(lines) == 0 {
		return nil
	}

	if len(lines) <= c.chunkSize {
		return []model.LogChunk{
			{
				Lines:      lines,
				StartLine:  lines[0].Number,
				EndLine:    lines[len(lines)-1].Number,
				SourceName: sourceName,
			},
		}
	}

	var chunks []model.LogChunk
	step := c.chunkSize - c.overlap

	for i := 0; i < len(lines); i += step {
		end := i + c.chunkSize
		if end > len(lines) {
			end = len(lines)
		}

		chunkLines := lines[i:end]
		chunks = append(chunks, model.LogChunk{
			Lines:      chunkLines,
			StartLine:  chunkLines[0].Number,
			EndLine:    chunkLines[len(chunkLines)-1].Number,
			SourceName: sourceName,
		})

		if end == len(lines) {
			break
		}
	}

	return chunks
}
