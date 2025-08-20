package formats

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type TOCEntry struct {
	Offset      uint64
	FilenameLen uint64
	Filename    string
}

type TOCReader struct {
	file *os.File
}

func NewTOCReader(path string) (*TOCReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open TOC file: %v", err)
	}

	return &TOCReader{
		file: file,
	}, nil
}

func (r *TOCReader) Parse() (*[]TOCEntry, error) {
	entries := make([]TOCEntry, 0)

	scanner := bufio.NewScanner(r.file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 3 {
			entry := TOCEntry{}

			fmt.Sscanf(parts[0], "%d", &entry.Offset)
			fmt.Sscanf(parts[1], "%d", &entry.FilenameLen)
			fmt.Sscanf(parts[2], "%s", &entry.Filename)

			entries = append(entries, entry)
		}
	}

	return &entries, scanner.Err()
}
