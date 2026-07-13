package utils

import (
	"fmt"
	"os"
	"strings"
)

// cleanText normalizes line endings and splits text into individual lines.
// Converts both Windows (\r\n) and old Mac (\r) line endings to Unix (\n) format.
func cleanText(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	cleaned := strings.Split(text, "\n")
	return cleaned
}

// readFile reads a banner file and returns its lines as a string slice.
// Normalizes line endings to Unix format for consistent processing.
func readFile(path string) ([]string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(string(file), "\r\n", "\n"), "\n"), nil
}

// GenerateASCII converts text into ASCII art using the specified banner style.
// Supported banner styles: "standard", "shadow", "thinkertoy" (defaults to "standard" if empty).
// Returns an error if the banner style is invalid or if any character is outside the ASCII range 32-126.
func GenerateASCII(text, banner string) (string, error) {
	// Set default banner style if not provided
	if banner == "" {
		banner = "standard"
	}
	
	// Validate banner style
	if banner != "standard" && banner != "thinkertoy" && banner != "shadow" {
		return "", fmt.Errorf("invalid banner style. %s", banner)
	}
	
	// Read the banner file
	bs := fmt.Sprintf("banners/%s.txt", banner)
	content, err := readFile(bs)
	if err != nil {
		return "", err
	}
	
	// Split input text into lines
	inputs := cleanText(text)
	
	var result strings.Builder
	
	// Process each line of input
	for _, input := range inputs {
		// Empty lines result in a single newline
		if input == "" {
			result.WriteString("\n")
			continue
		}
		
		// Each character is rendered as 8 rows of ASCII art
		for row := range 8 {
			for i := 0; i < len(input); i++ {
				// Get ASCII value of the character
				ASCIIval := int(input[i])
				
				// Validate character is in the acceptable range (space to ~)
				if ASCIIval < 32 || ASCIIval > 126 {
					return "", fmt.Errorf("invalid ASCIIval. %d", ASCIIval)
				}
				
				// Calculate starting index in the banner file for this character
				// Each character occupies 9 lines: 1 header line + 8 content lines
				startIdx := (ASCIIval-32)*9 + 1
				if startIdx+8 < len(content) {
					result.WriteString(content[startIdx+row])
				}
			}
			result.WriteString("\n")
		}
	}
	
	return result.String(), nil
}
