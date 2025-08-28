package formats

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type YdcData struct{
	MainDeck YdcDeck
	SideDeck YdcDeck
	ExtraDeck YdcDeck

}

type YdcDeck struct {
	Size uint16
	CardIds []uint16
}

func ReadYdc(path string) (*YdcData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open ydc file: %v", err)
	}
	defer file.Close()

	if _, err := file.Seek(int64(0x8), io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to seek to start of ydc file: %v", err)
	}

	reader := bufio.NewReader(file)
	mainDeck, err := readDeck(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read ydc deck: %v", err)
	}

	sideDeck, err := readDeck(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read ydc deck: %v", err)
	}

	extraDeck, err := readDeck(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read ydc deck: %v", err)
	}


	return &YdcData{
		MainDeck: *mainDeck,
		SideDeck: *sideDeck,
		ExtraDeck: *extraDeck,
	}, nil
}

func readDeck(reader io.Reader) (*YdcDeck, error) {
	var size uint16
	var cardIds []uint16

	if err := binary.Read(reader, binary.LittleEndian, &size); err != nil {
		return nil, err
	}

	for i := uint16(0); i < size; i += 1 {
		var id uint16
		if err := binary.Read(reader, binary.LittleEndian, &id); err != nil {
			return nil, err
		}

		cardIds = append(cardIds, id)
	}

	return &YdcDeck{Size: size, CardIds: cardIds}, nil
}