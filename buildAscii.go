package main

import "strings"

func buildAscii(subText string, lines []string, banner []string, colorCode string, hasColor bool) string {
	var result strings.Builder

	for _, line := range lines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		for row := 1; row < 9; row++ {
			for i, char := range line {
				if char < 32 || char > 126 {
					continue
				}
				index := (int(char) - 32) * 9

				match := false

				if subText == "" {
					match = true
				} else {
					for j := 0; j <= len(line)-len(subText); j++ {
						if line[j:j+len(subText)] == subText {
							if i >= j && i < j+len(subText) {
								match = true
								break
							}
						}
					}
				}

				if hasColor && match {
					result.WriteString(colorCode + banner[index+row] + reset)
				} else {
					result.WriteString(banner[index+row])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
