package main

import (
	"fmt"
	"os"
	"strings"
)

func getInputText() (string, string) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [STRING]")
		os.Exit(1)
	}
	text := os.Args[1]
	bannerFile := "standard" + ".txt"
	if len(os.Args) > 2 {
		if !strings.HasSuffix(os.Args[2], ".txt") {
			bannerFile = os.Args[2] + ".txt"
		} else {
			bannerFile = os.Args[2]
		}

	}
	text = strings.ReplaceAll(text, "\\n", "\n")
	return text, bannerFile
}
