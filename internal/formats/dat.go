package formats

import (
	"fmt"
	"os"

	"github.com/davidaburns/ylotdle-tools/internal/utilities"
)

type DatReader struct {
	outputPath string
	file       *os.File
}

func NewDatReader(path string, outputPath string) (*DatReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open DAT file: %v", err)
	}

	return &DatReader{
		outputPath: fmt.Sprintf("%s/output/", outputPath),
		file:       file,
	}, nil
}

func (r *DatReader) ExtractDatEntryBytes(entry *TocEntry) ([]byte, error) {
	buffer := make([]byte, entry.Size)
	bytesRead, err := r.file.ReadAt(buffer, int64(entry.Offset))
	if err != nil {
		return nil, err
	}

	return buffer[:bytesRead], nil
}

func (r *DatReader) WriteDatEntryToFile(name string, bytes []byte) error {
	path := fmt.Sprintf("%s/%s", r.outputPath, name)
	return utilities.WriteBytesToFile(path, bytes) 
}

func (r *DatReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}

	return nil
}
