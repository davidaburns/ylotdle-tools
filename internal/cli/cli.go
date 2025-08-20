package cli

import "flag"

type CliArguments struct {
	Path string
}

func ParseCliArguments() *CliArguments {
	defaultPath := "./"
	path := flag.String("path", defaultPath, "Path to .toc & .dat files")

	flag.Parse()
	return &CliArguments{
		Path: *path,
	}
}
