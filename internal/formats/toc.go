package formats

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TocEntry struct {
	Offset      uint64
	Size        uint64
	FilenameLen uint64
	Filename    string
}

func ReadToc(path string) ([]TocEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read toc file: %v", err)
	}
	defer file.Close()

	entries := make([]TocEntry, 0)
	offset := uint64(0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line == "UT" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 3 {
			entry := TocEntry{}

			size, err := strconv.ParseUint(parts[0], 16, 64)
			if err != nil {
				return nil, fmt.Errorf("failed to read toc entry line: %v", err)
			}

			fmt.Sscanf(parts[1], "%d", &entry.Filename)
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

	return entries, nil
}
