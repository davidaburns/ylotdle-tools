package bin

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/davidaburns/ylotdle-tools/internal/utilities"
)

type CardDescData struct {
	Descriptions []CardDesc
}

type CardDesc struct {
	Index       uint32
	Description string
}

func ReadCardDescBin(path string, indexes []CardIndex) (*CardDescData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load CARD_Desc file: %v", err)
	}
	defer file.Close()

	descs := make([]CardDesc, 0)
	for _, idx := range indexes {
		if _, err := file.Seek(int64(idx.DescriptionOffset), io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek to description offset: %v", err)
		}

		desc, err := utilities.ReadUtf16NullTerminatedString(file, binary.LittleEndian)
		if err != nil {
			return nil, fmt.Errorf("failed to read description: %v", err)
		}

		if desc != "" {
			descs = append(descs, CardDesc{
				Index:       idx.DescriptionOffset,
				Description: desc,
			})
		}
	}

	return &CardDescData{Descriptions: descs}, nil
}
