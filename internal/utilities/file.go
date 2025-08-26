package utilities

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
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

func ExtractBytesFromFile(file *os.File, size int64, at int64) ([]byte, error) {
	buffer := make([]byte, size)
	read, err := file.ReadAt(buffer, at)
	if err != nil {
		return nil, err
	}

	return buffer[:read], nil
}

func WriteBytesToFile(filename string, bytes []byte) error {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(filename, os.O_WRONLY | os.O_CREATE | os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(bytes)
	return err
	
}