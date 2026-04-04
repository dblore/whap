package input

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/dblore/whap/internal/model"
)

type Reader struct {
	sourceName string
	reader     io.Reader
	closer     io.Closer
}

func NewFromStdin() (*Reader, error) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat stdin: %w", err)
	}
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return nil, fmt.Errorf("no input piped to stdin (use --file to read from a file, or pipe data to whap)")
	}
	return &Reader{
		sourceName: "stdin",
		reader:     os.Stdin,
	}, nil
}

func NewFromFile(path string) (*Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %q: %w", path, err)
	}
	return &Reader{
		sourceName: path,
		reader:     f,
		closer:     f,
	}, nil
}

func (r *Reader) ReadAll() ([]model.LogLine, error) {
	defer func() {
		if r.closer != nil {
			r.closer.Close()
		}
	}()

	var lines []model.LogLine
	scanner := bufio.NewScanner(r.reader)

	// 1MB buffer to handle long lines (default is 64KB).
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 1024*1024)

	lineNum := 1
	for scanner.Scan() {
		lines = append(lines, model.LogLine{
			Number: lineNum,
			Text:   scanner.Text(),
		})
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input: %w", err)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("input is empty")
	}

	return lines, nil
}

func (r *Reader) SourceName() string {
	return r.sourceName
}
