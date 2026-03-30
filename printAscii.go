package main

import "fmt"

func printAscii(lines []string, banner []string) {
	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		}
		for row := 1; row < 9; row++ {
			for _, char := range line {
				if char < 32 || char > 126 {
					continue
				}
				ascii := int(char)
				index := (ascii - 32) * 9
				fmt.Print(banner[index+row])
			}
			fmt.Println()
		}
	}
}
