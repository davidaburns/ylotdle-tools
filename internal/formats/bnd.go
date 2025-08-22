package formats

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

type BndReader struct {
	file *os.File
	fileInfo os.FileInfo
}

type BndData struct {
	Count uint32
	Strings []string
}

func NewBndReader(path string) (*BndReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open BND file: %v", err)
	}

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to obtain BND file stats: %v", err)
	}

	return &BndReader{
		file: file,
		fileInfo: info,
	}, nil
}

func (r *BndReader) Parse() (*BndData, error) {
	data := &BndData{Strings: make([]string, 0)}
	if err := binary.Read(r.file, binary.BigEndian, &data.Count); err != nil {
		return nil, fmt.Errorf("failed to parse BND string count: %v", err)
	}

	offsets, err := r.parseStringOffsets()
	if err != nil {
		return nil, fmt.Errorf("failed to parse BND offsets: %v", err)
	}

	strings, err := r.parseStrings(offsets)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BND strings: %v", err)
	}
	
	data.Strings = strings
	return data, nil
}

func (r *BndReader) parseStringOffsets() ([]uint32, error) {
	var offsets []uint32
	var breakout uint32
	for {
		var offset uint32
		if err := binary.Read(r.file, binary.BigEndian, &offset); err != nil {
			if err == io.EOF {
				break
			}

			return nil, err
		}

		if len(offsets) == 0 {
			breakout = offset
		}

		offsets = append(offsets, offset)
		currentPos, _ := r.file.Seek(0, io.SeekCurrent)
		if uint32(currentPos) >= breakout {
			break
		}
 	}
	
	offsets = append(offsets, uint32(r.fileInfo.Size()))
	return offsets, nil
}

func (r *BndReader) parseStrings(offsets []uint32) ([]string, error) {
	strs := make([]string, 0, len(offsets))
	decoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()

	for i := 0; i < len(offsets)-1; i += 1 {
		start := offsets[i]
		next := offsets[i+1]
		length := next - start

		if _, err := r.file.Seek(int64(start), io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek to BND offset: %v", int64(start))
		}

		bytes := make([]byte, length)
		if _, err := r.file.Read(bytes); err != nil {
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


func (r *BndReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}

	return nil
}