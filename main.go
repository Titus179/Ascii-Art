package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Check argument exists
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <string> [banner]")
		return
	}

	// Get input text
	word := os.Args[1]

	// Default banner
	banner := "standard.txt"

	// Use custom banner if provided
	if len(os.Args) == 3 {
		banner = os.Args[2] + ".txt"
	}

	// Read banner file
	data, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Normalize and split lines
	content := string(data)
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	// Split input on literal \n
	parts := strings.Split(word, "\\n")

	// Print each part
	for _, part := range parts {

		// Print 8 rows
		for row := 1; row <= 8; row++ {

			// Print characters side by side
			for _, char := range part {

				startLine := (int(char) - 32) * 9

				fmt.Print(lines[startLine+row])
			}

			// Next row
			fmt.Println()
		}
	}
}
