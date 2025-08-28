package formats

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/davidaburns/ylotdle-tools/internal/utilities"
)

const (
	ZIB_READ_SIZE = 4
	ZIB_FILE_INDEX_SIZE = 64
)

type ZibReader struct {
	Entries []ZibEntry
	file *os.File
	outputPath string
}

type ZibEntry struct {
	Start int64
	Size int64
	Name string
}

func NewZibReader(path string) (*ZibReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open zib file: %v", err)
	}

	return &ZibReader{
		Entries: make([]ZibEntry, 0),
		file: file,
		outputPath: strings.ReplaceAll(path, ".", "_"),
	}, nil
}

func (zr *ZibReader) ReadZibEntries() error {
	start := int64(^uint64(0) >> 1)
	for {
		currentPos, err := zr.file.Seek(0, io.SeekCurrent)
		if err != nil {
			return fmt.Errorf("failed to read zib file: %v", err)
		}

		if currentPos + 64 > start {
			break
		}

		startBytes := make([]byte, ZIB_READ_SIZE)
		if _, err := zr.file.Read(startBytes); err != nil {
			return fmt.Errorf("failed to read zib file: %v", err)
		}

		fileStart := int64(binary.BigEndian.Uint32(startBytes))
		fileStart = (fileStart / ZIB_READ_SIZE) * ZIB_READ_SIZE

		sizeBytes := make([]byte, ZIB_READ_SIZE)
		if _, err = zr.file.Read(sizeBytes); err != nil {
			return fmt.Errorf("failed to read zib file: %v", err)
		}

		fileSize := int64(binary.BigEndian.Uint32(sizeBytes))

		nameBytes := make([]byte, ZIB_FILE_INDEX_SIZE-ZIB_READ_SIZE*2)
		if _, err = zr.file.Read(nameBytes); err != nil {
			return fmt.Errorf("failed to read zib file: %v", err)
		}

		fileName := strings.TrimRight(string(nameBytes), "\x00")
		if fileStart < start {
			start = fileStart
		}

		zr.Entries = append(zr.Entries, ZibEntry{Start: fileStart, Size: fileSize, Name: fileName})
	}

	return nil
}

func (zr *ZibReader) WriteZibEntryToFile(entry *ZibEntry, bytes []byte) error {
	path := fmt.Sprintf("%s/%s", zr.outputPath, entry.Name)
	return utilities.WriteBytesToFile(path, bytes)
}

func (zr *ZibReader) ExtractZibEntryBytes(entry *ZibEntry) ([]byte, error) {
	bytes, err := utilities.ExtractBytesFromFile(zr.file, entry.Size, entry.Start)
	if err != nil {
		return nil, err
	}

	return bytes, err
}

func (zr *ZibReader) Close() error {
	if zr.file != nil {
		return zr.file.Close()
	}

	return nil
}
