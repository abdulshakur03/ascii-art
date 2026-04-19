package main

import (
	"flag"
	"fmt"
	"strings"
)

func getInputText() (string, string, string, string, string, error) {

	var text string
	var subText string

	output := flag.String("output", "", "enter output file")
	color := flag.String("color", "", "Input desires color for text")
	banner := flag.String("banner", "standard", "enter banner file")

	flag.Parse()
	arg := flag.Args()

	if len(arg) < 1 {
		return "", "", "", "", "", fmt.Errorf("Usage: go run . [OPTION] [STRING] [BANNER]")
	}

	text = arg[0]
	bannerFile := *banner
	outputFile := *output
	colorType := *color

	if len(arg) > 1 {
		bannerFile = arg[1]
	}

	if len(arg) > 2 {
		subText = arg[0]
		text = arg[1]
		bannerFile = arg[2]
	}

	if !strings.HasSuffix(bannerFile, ".txt") {
		bannerFile += ".txt"
	}

	text = strings.ReplaceAll(text, "\\n", "\n")
	return text, subText, bannerFile, outputFile, colorType, nil
}
