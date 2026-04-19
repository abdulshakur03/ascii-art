package main

import "strings"

func splitInputLines(text string) []string {
	if text == "" {
		return []string{}
	}

	if text == "\n" {
		return []string{""}
	}

	return strings.Split(text, "\n")
}
