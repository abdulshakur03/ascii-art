package main

import (
	"fmt"
	"os"
	"strings"
)

var colors = map[string](string){
	"black":  "\033[30m",
	"red":    "\033[31m",
	"green":  "\033[32m",
	"yellow": "\033[33m",
	"blue":   "\033[34m",
	"purple": "\033[35m",
	"white":  "\033[37m",
	"pink":   "\033[38;5;212m", // (bright pink) or \033[38;5;206m
	"orange": "\033[38;5;208m", //(dark orange) or \033[38;5;214m
	"indigo": "\033[38;5;54m",  //(deep indigo)
	"violet": "\033[38;5;135m",
}
var reset = "\033[0m"

func main() {
	text, subText, bannerFile, outputFile, color, err := getInputText()

	if err != nil {
		fmt.Println(err)
		return
	}

	banner, err := readBannerFile(bannerFile)
	if err != nil {
		fmt.Println("Error reading banner file. ", err)
		return
	}

	lines := splitInputLines(text)

	colorCode, hasColor := colors[color]

	ascii := buildAscii(subText, lines, banner, colorCode, hasColor)

	if outputFile != "" {
		clean := ascii

		if hasColor {
			clean = strings.ReplaceAll(clean, colorCode, "")
			clean = strings.ReplaceAll(clean, reset, "")
		}
		err := os.WriteFile(outputFile, []byte(clean), 0644)
		if err != nil {
			fmt.Println("error writing to file.", err)
			os.Exit(1)
		}
	} else {
		fmt.Print(ascii)
	}

}
