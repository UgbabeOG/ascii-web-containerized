package utils

import (
	"fmt"
	"os"
	"strings"
)

func cleanText(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	cleaned := strings.Split(text, "\n")
	return cleaned
}

func readFile(path string) ([]string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(string(file), "\r\n", "\n"), "\n"), nil
}

func GenerateASCII(text, banner string) (string, error) {
	if banner == "" {
		banner = "standard"
	}
	if banner != "standard" && banner != "thinkertoy" && banner != "shadow" {
		return "", fmt.Errorf("invalid banner style. %s", banner)
	}
	bs := fmt.Sprintf("banners/%s.txt", banner)
	content, err := readFile(bs)
	if err != nil {
		return "", err
	}
	inputs := cleanText(text)
	var result strings.Builder
	for _, input := range inputs {
		if input == "" {
			result.WriteString("\n")
			continue
		}
		for row := range 8 {
			for i := 0; i < len(input); i++ {
				ASCIIval := int(input[i])
				if ASCIIval < 32 || ASCIIval > 126 {
					return "", fmt.Errorf("invalid ASCIIval. %d", ASCIIval)
				}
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
