package main

import "fmt"

func main() {
	text, bannerFile := getInputText()

	banner, err := readBannerFile(bannerFile)

	if err != nil {
		fmt.Println("Error reading file.\n", err)
		return
	}
	lines := splitInputLines(text)

	printAscii(lines, banner)
}
