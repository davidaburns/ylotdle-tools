package main

import (
	"log"

	"github.com/davidaburns/ylotdle-tools/build"
	"github.com/davidaburns/ylotdle-tools/internal/formats/bin"
)

const TOC_FILENAME string = "YGO_2020.toc"
const DAT_FILENAME string = "YGO_2020.dat"

func main() {
	//args := cli.ParseCliArguments()
	build := build.NewBuildInfo()
	log.Print(build.String())

	// tocReader, err := formats.NewTOCReader(fmt.Sprintf("%s/%s", args.Path, TOC_FILENAME))
	// if err != nil {
	// 	log.Fatalf("Error opening TOC reader: %v", err)
	// 	os.Exit(1)
	// }
	// defer tocReader.Close()

	// datReader, err := formats.NewDATReader(fmt.Sprintf("%s/%s", args.Path, DAT_FILENAME), args.OutputPath)
	// if err != nil {
	// 	log.Fatalf("Error opening DAT reader: %v", err)
	// }
	// defer datReader.Close()

	// entries, err := tocReader.Parse()
	// if err != nil {
	// 	log.Fatalf("Error parsing TOC file: %v", err)
	// }

	// for _, entry := range *entries {
	// 	log.Printf("%s (Offset=%d, Size=%d, FilenameLen=%d)", entry.Filename, entry.Offset, entry.Size, entry.FilenameLen)
	// 	data, err := datReader.ExtractEntry(&entry)
	// 	if err != nil {
	// 		log.Fatalf("Failed to obtain TOC entry bytes from DAT file: %v", err)
	// 		continue
	// 	}

	// 	err = datReader.WriteEntryToFile(entry.Filename, data)
	// 	if err != nil {
	// 		log.Fatalf("Failed to write TOC entry to file: %v", err)
	// 		continue
	// 	}
	// }

	// dfyReader, err := formats.NewDfymooReader("./dist/output/pdui/doShared.dfymoo")
	// if err != nil {
	// 	log.Fatalf("Failed to read Dfymoo file: %v", err)
	// 	os.Exit(1)
	// }
	// defer dfyReader.Close()

	// data, err := dfyReader.Parse()
	// if err != nil {
	// 	log.Fatalf("Failed to parse Dfymoo file: %v", err)
	// 	os.Exit(1)
	// }

	// log.Printf("Type: %v, Version: %v, W: %d, H: %d", data.ImageType, data.ImageTypeVersion, data.Width, data.Height)
	// for _, item := range data.Items {
	// 	log.Printf("Name: %v (Source: %+v, Offset: %+v)", item.Name, item.Source, item.Offset)
	// }

	// bndReader, err := formats.NewBndReader("./dist/output/strings/Strings_STEAM_E.BND")
	// if err != nil {
	// 	log.Fatalf("Failed to read BDN file: %v", err)
	// 	os.Exit(1)
	// }
	// defer bndReader.Close()

	// data, err := bndReader.Parse()
	// if err != nil {
	// 	log.Fatalf("Failed to parse BDN file: %v", err)
	// 	os.Exit(1)
	// }

	// for _, str := range data.Strings {
	// 	log.Println(str)
	// }

	// log.Printf("BND Strings Count: %v", data.Count)
	// log.Printf("BND len(Strings) Count: %v", len(data.Strings))

	kana, err := bin.ReadCardKanaBin("./dist/output/bin/CARD_Kana1_E.bin")
	if err != nil {
		log.Fatalf("Failed to read CARD_Kana bin data: %v", err)
	}

	for _, kanaStr := range kana.Kana {
		log.Println(kanaStr)
	}
}
