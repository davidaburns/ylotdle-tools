package main

import (
	"fmt"
	"log"
	"os"

	"github.com/davidaburns/ylotdle-tools/internal/cli"
	"github.com/davidaburns/ylotdle-tools/internal/formats"
)

const TOC_FILENAME string = "YGO_2020.toc"
const DAT_FILENAME string = "YGO_2020.dat"

func main() {
	args := cli.ParseCliArguments()

	tocReader, err := formats.NewTOCReader(fmt.Sprintf("%s/%s", args.Path, TOC_FILENAME))
	if err != nil {
		log.Fatalf("Error opening TOC reader: %v", err)
		os.Exit(1)
	}

	entries, err := tocReader.Parse()
	if err != nil {
		log.Fatalf("Error parsing TOC file: %v", err)
	}

	for _, entry := range *entries {
		log.Print(entry.Filename)
	}
}
