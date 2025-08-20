package cli

import "flag"

type CliArguments struct {
	Path       string
	OutputPath string
}

func ParseCliArguments() *CliArguments {
	defaultPath := "./"
	defaultOutputPath := "./"

	path := flag.String("path", defaultPath, "Path to .toc & .dat files")
	outputPath := flag.String("out", defaultOutputPath, "Path to output extracted files")

	flag.Parse()
	return &CliArguments{
		Path:       *path,
		OutputPath: *outputPath,
	}
}
