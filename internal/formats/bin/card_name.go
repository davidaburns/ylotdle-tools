package bin

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/davidaburns/ylotdle-tools/internal/utilities"
)

type CardNameData struct {
	Names []CardName
}

type CardName struct {
	Index uint32
	Name  string
}

func ReadCardNameBin(path string, indexes []CardIndex) (*CardNameData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load CARD_Name file: %v", err)
	}
	defer file.Close()

	names := make([]CardName, 0)
	for _, idx := range indexes {
		if _, err := file.Seek(int64(idx.NameOffset), io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek to name offset: %v", err)
		}

		name, err := utilities.ReadUtf16NullTerminatedString(file, binary.LittleEndian)
		if err != nil {
			return nil, fmt.Errorf("failed to read name: %v", err)
		}

		if name != "" {
			names = append(names, CardName{
				Index: idx.NameOffset,
				Name:  name,
			})
		}
	}

	return &CardNameData{Names: names}, nil
}
