package formats

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
)

type DfymooData struct {
	ImageType string
	ImageTypeVersion int64
	Width int64
	Height int64
	Items []DfymooItem
}

type DfymooItem struct {
	Name string
	Source *DfymooRect
	Offset *DfymooRect
}

type DfymooRect struct {
	X, Y int64
	Width, Height int64
}

type DfymooReader struct {
	file *os.File
}

func NewDfymooReader(path string) (*DfymooReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open Dfymoo file: %v", err)
	}

	return &DfymooReader{
		file: file,
	}, nil
}

func (r *DfymooReader) Parse() (*DfymooData, error) {
	scanner := bufio.NewScanner(r.file)
	data := &DfymooData{ Items: make([]DfymooItem, 0), }
	currentItem := DfymooItem{}

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), " ")
		
		switch line[0][0] {
		case 'i':
			data.ImageType = line[1]
			v, err := strconv.ParseInt(line[2], 10, 64)
			if err != nil {
				return nil, err
			}

			data.ImageTypeVersion = v
		case 'w':
			w, err := strconv.ParseInt(line[1], 10, 64);
			if err != nil {
				return nil, err
			}

			data.Width = w
		case 'h':
			h, err := strconv.ParseInt(line[1], 10, 64);
			if err != nil {
				return nil, err
			}

			data.Height = h
		case 'n':
			currentItem.Name = line[1]
		case 's':
			rect, err := r.parseImageRect(line[1:])
			log.Println(rect)
			if err != nil {
				return nil, err
			}
			currentItem.Source = rect
		case 'o':
			rect, err := r.parseImageRect(line[1:])
			if err != nil {
				return nil, err
			}
			currentItem.Offset = rect
		case '~':
			if !reflect.ValueOf(currentItem).IsZero() {
				data.Items = append(data.Items, currentItem)
			}
			
			currentItem = DfymooItem{}
		}
		
	}

	return data, nil
}

func (r *DfymooReader) parseImageRect(slice []string) (*DfymooRect, error) {
	x, err := strconv.ParseInt(slice[0], 10, 64)
	if err != nil {
		return nil, err
	}
	y, err := strconv.ParseInt(slice[1], 10, 64)
	if err != nil {
		return nil, err
	}
	w, err := strconv.ParseInt(slice[2], 10, 64)
	if err != nil {
		return nil, err
	}
	h, err := strconv.ParseInt(slice[3], 10, 64)
	if err != nil {
		return nil, err
	}

	return &DfymooRect{X: x, Y: y, Width: w, Height: h}, nil
}

func (r *DfymooReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}

	return nil
}