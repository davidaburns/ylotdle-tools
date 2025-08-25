package utilities

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"unicode/utf16"
)

func ReadUtf16NullTerminatedString(file *os.File, order binary.ByteOrder) (string, error) {
	reader := bufio.NewReader(file)
	var bytes []uint16
	for {
		var char uint16
		if err := binary.Read(reader, order, &char); err != nil {
			if err == io.EOF {
				break
			}

			return "", err
		}

		if char == 0x00 {
			break
		}

		bytes = append(bytes, char)
	}

	return string(utf16.Decode(bytes)), nil
}