package main

import (
	"os"
	"strings"
)

func readBannerFile(fileName string) ([]string, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	banner := strings.Split(content, "\n")

	return banner, nil

}
