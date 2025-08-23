package formats

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

type BndData struct {
	Count uint32
	Strings []string
}

func ReadBnd(path string) (*BndData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open BND file: %v", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to obtain BND file stats: %v", err)
	}

	var count uint32
	if err := binary.Read(file, binary.BigEndian, &count); err != nil {
		return nil, fmt.Errorf("failed to parse BND string count: %v", err)
	}

	offsets, err := parseStringOffsets(file, info)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BND offsets: %v", err)
	}

	strings, err := parseStrings(file, offsets)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BND strings: %v", err)
	}

	if uint32(len(strings)) != count {
		return nil, fmt.Errorf("parsed BND strings does not match file expected count")
	}
	
	return &BndData{
		Strings: strings,
	}, nil
}


func parseStringOffsets(file *os.File, info os.FileInfo) ([]uint32, error) {
	var offsets []uint32
	var breakout uint32
	for {
		var offset uint32
		if err := binary.Read(file, binary.BigEndian, &offset); err != nil {
			if err == io.EOF {
				break
			}

			return nil, err
		}

		if len(offsets) == 0 {
			breakout = offset
		}

		offsets = append(offsets, offset)
		currentPos, _ := file.Seek(0, io.SeekCurrent)
		if uint32(currentPos) >= breakout {
			break
		}
 	}
	
	offsets = append(offsets, uint32(info.Size()))
	return offsets, nil
}

func parseStrings(file *os.File, offsets []uint32) ([]string, error) {
	strs := make([]string, 0, len(offsets))
	decoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()

	for i := 0; i < len(offsets)-1; i += 1 {
		start := offsets[i]
		next := offsets[i+1]
		length := next - start

		if _, err := file.Seek(int64(start), io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek to BND offset: %v", int64(start))
		}

		bytes := make([]byte, length)
		if _, err := file.Read(bytes); err != nil {
			return nil, fmt.Errorf("failed to read BND string bytes: %v", err)
		}

		result, err := decoder.Bytes(bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to decode UTF16 bytes: %v", err)
		}

		encodedString := strings.TrimRight(string(result), "\x00")
		strs = append(strs, encodedString)
	}

	return strs, nil
}