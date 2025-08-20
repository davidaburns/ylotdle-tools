package formats

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type TOCEntry struct {
	Offset      uint64
	Size        uint64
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

	info, err := os.Stat(file.Name())
	if err != nil {
		return nil, err
	}

	log.Printf("TOC File: %s: Size=%d", info.Name(), info.Size())
	return &TOCReader{
		file: file,
	}, nil
}

func (r *TOCReader) Parse() (*[]TOCEntry, error) {
	entries := make([]TOCEntry, 0)
	offset := uint64(0)

	scanner := bufio.NewScanner(r.file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line == "UT" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 3 {
			entry := TOCEntry{}

			size, err := strconv.ParseUint(parts[0], 16, 64)
			if err != nil {
				return nil, err
			}

			fmt.Sscanf(parts[1], "%d", &entry.FilenameLen)
			entry.Filename = strings.ReplaceAll(strings.Join(parts[2:], " "), "\\", "/")
			entry.Size = size
			entry.Offset = offset

			entries = append(entries, entry)
			offset += entry.Size
			if offset % 4 > 0 {
				offset += 4 - (offset % 4)
			}
		}
	}

	return &entries, scanner.Err()
}

func (r *TOCReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}

	return nil
}
