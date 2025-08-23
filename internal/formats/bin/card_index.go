package bin

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type CardIndexData struct{
	Indexes []CardIndex
}

type CardIndex struct {
	NameOffset uint32
	DescriptionOffset uint32
}

func ReadCardIndexBin(path string) (*CardIndexData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load CARD_Index file: %v", err)
	}
	defer file.Close()

	indexes := make([]CardIndex, 0)
	for {
		var nameOffset uint32
		var descriptionOffset uint32
		if err := binary.Read(file, binary.LittleEndian, &nameOffset); err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("failed to read card name offset: %v", err)
		}

		if err := binary.Read(file, binary.LittleEndian, &descriptionOffset); err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("failed to read card description offset: %v", err)
		}

		indexes = append(indexes, CardIndex{
			NameOffset: nameOffset, 
			DescriptionOffset: descriptionOffset,
		})
	}

	return &CardIndexData{
		Indexes: indexes,
	}, nil
}