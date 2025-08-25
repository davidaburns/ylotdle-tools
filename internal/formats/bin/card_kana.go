package bin

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type CardKanaData struct {
	Kana []string
}

func ReadCardKanaBin(path string) (*CardKanaData, error) {
	data := &CardKanaData{Kana: make([]string, 0)}

	path2 := strings.Replace(path, "CARD_Kana1_", "CARD_Kana2_", -1)
	path3 := strings.Replace(path, "CARD_Kana1_", "CARD_Kana3_", -1)

	if _, err := os.Stat(path2); os.IsNotExist(err) {
		return nil, fmt.Errorf("failed finding CARD_Kana2 bin: %v", err)
	}
	if _, err := os.Stat(path3); os.IsNotExist(err) {
		return nil, fmt.Errorf("error finding CARD_Kana3 bin: %v", err)
	}

	file1, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed reading CARD_Kana1 bin: %v", err)
	}
	defer file1.Close()

	file2, err := os.Open(path2)
	if err != nil {
		return nil, fmt.Errorf("failed reading CARD_Kana2 bin: %v", err)
	}
	defer file2.Close()

	file3, err := os.Open(path3)
	if err != nil {
		return nil, fmt.Errorf("failed reading CARD_Kana3 bin: %v", err)
	}
	defer file3.Close()

	reader1 := bufio.NewReader(file1)
	reader2 := bufio.NewReader(file2)
	reader3 := bufio.NewReader(file3)
	for {
		raw1 := make([]byte, 2)
		raw2 := make([]byte, 2)
		raw3 := make([]byte, 2)

		_, err1 := io.ReadFull(reader1, raw1)
		_, err2 := io.ReadFull(reader2, raw2)
		_, err3 := io.ReadFull(reader3, raw3)

		if err1 != nil || err2 != nil || err3 != nil {
			break
		}

		str1 := strings.TrimRight(string(raw1), "\x00")
		str2 := strings.TrimRight(string(raw2), "\x00")
		str3 := strings.TrimRight(string(raw3), "\x00")

		data.Kana = append(data.Kana, str1+str2+str3)
	}

	return data, nil
}
