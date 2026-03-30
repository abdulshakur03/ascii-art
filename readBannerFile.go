package main

import (
	"os"
	"strings"
)

func readBannerFile(fileName string) ([]string, error) {
	content, err := os.ReadFile(fileName)

	if err != nil {
		return nil, err
	}
	readFile := strings.ReplaceAll(string(content), "\r\n", "\n")
	banner := strings.Split(readFile, "\n")

	return banner, nil
}
