package main

import (
	"log"
	"os"

	"github.com/davidaburns/ylotdle-tools/build"
	"github.com/davidaburns/ylotdle-tools/internal/formats/bin"
)

const TOC_FILENAME string = "YGO_2020.toc"
const DAT_FILENAME string = "YGO_2020.dat"

func main() {
	build := build.NewBuildInfo()
	log.Print(build.String())

	indexes, err := bin.ReadCardIndexBin("./dist/output/bin/CARD_Indx_E.bin")
	if err != nil {
		log.Fatalf("Failed to read CARD_Indx: %v", err)
		os.Exit(1)
	}

	log.Printf("len(indexes)=%v", len(indexes.Indexes))

	// names, err := bin.ReadCardNameBin("./dist/output/bin/CARD_Name_E.bin", indexes.Indexes)
	// if err != nil {
	// 	log.Fatalf("Failed to read CARD_Name: %v", err)
	// 	os.Exit(1)
	// }

	// for _, name := range names.Names {
	// 	log.Printf("Index: %v, Name=%v", name.Index, name.Name)
	// }

	descs, err := bin.ReadCardDescBin("./dist/output/bin/CARD_Desc_E.bin", indexes.Indexes)
	if err != nil {
		log.Fatalf("Failed to read CARD_Desc: %v", err)
	}

	for _, desc := range descs.Descriptions {
		log.Printf("Index: %v, Desc: %v", desc.Index, desc.Description)
	}
}
