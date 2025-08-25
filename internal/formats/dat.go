package formats

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

type DATReader struct {
	outputPath string
	file       *os.File
}

func NewDATReader(path string, outputPath string) (*DATReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open DAT file: %v", err)
	}

	info, err := os.Stat(file.Name())
	if err != nil {
		return nil, err
	}

	log.Printf("DAT File: %s: Size=%d", info.Name(), info.Size())
	return &DATReader{
		outputPath: fmt.Sprintf("%s/output/", outputPath),
		file:       file,
	}, nil
}

func (r *DATReader) ExtractEntry(entry *TOCEntry) ([]byte, error) {
	buffer := make([]byte, entry.Size)
	bytesRead, err := r.file.ReadAt(buffer, int64(entry.Offset))
	if err != nil {
		return nil, err
	}

	return buffer[:bytesRead], nil
}

func (r *DATReader) WriteEntryToFile(name string, bytes []byte) error {
	path := fmt.Sprintf("%s/%s", r.outputPath, name)
	dir := filepath.Dir(path)

	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(bytes)
	return err
}

func (r *DATReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}

	return nil
}
