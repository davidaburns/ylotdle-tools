package main

import (
	"log"
	"os"

	"github.com/davidaburns/ylotdle-tools/build"
	"github.com/davidaburns/ylotdle-tools/internal/formats"
)

const TOC_FILENAME string = "YGO_2020.toc"
const DAT_FILENAME string = "YGO_2020.dat"

func main() {
	build := build.NewBuildInfo()
	log.Print(build.String())

	path := "dist/output/packs.zib"
	zibReader, err := formats.NewZibReader(path)
	if err != nil {
		log.Fatalf("Failed to create zib reader: %v", err)
		os.Exit(1)
	}

	err = zibReader.ReadZibEntries()
	if err != nil {
		log.Fatalf("Failed to read zib entries: %v", err)
		os.Exit(1)
	}

	for _, entry := range zibReader.Entries {
		log.Printf("(name=%v, start=%v, size=%v)", entry.Name, entry.Start, entry.Size)
		bytes, err := zibReader.ExtractZibEntryBytes(&entry)
		if err != nil {
			log.Fatalf("Failed to extract zib entry: %v", err)
			os.Exit(1)
		}

		if err = zibReader.WriteZibEntryToFile(&entry, bytes); err != nil {
			log.Fatalf("Failed to write zib entry to file: %v", err)
			os.Exit(1)
		}
	}
}
