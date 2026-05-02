package ascii

import (
	"ascii-art/banner"
	"fmt"
	"strings"
)

// GenerateASCII is the main entry point called by main.go
func GenerateASCII(input string, bannerName string) (string, error) {
	if input == "" {
		return "", nil
	}

	// 1. Load the specific banner file
	// We construct the path based on the bannerName provided
	filePath := "banners/" + bannerName + ".txt"
	bannerMap, err := banner.LoadBanner(filePath)
	if err != nil {
		return "", err
	}

	// 2. Handle the literal "\n" case
	if input == "\\n" {
		return "\n", nil
	}

	// 3. Split input by literal \n to handle multi-line requests
	parts := strings.Split(input, "\\n")
	var result strings.Builder

	// Track if we should print a newline for empty parts
	for _, part := range parts {
		if part == "" {
			result.WriteString("\n")
			continue
		}

		// Print each of the 8 lines for the current segment
		for line := 0; line < 8; line++ {
			for _, char := range part {
				// Safety check for non-ASCII characters
				if lines, ok := bannerMap[char]; ok {
					result.WriteString(lines[line])
				} else {
					return "", fmt.Errorf("character %q not found in banner %s", char, bannerName)
				}
			}
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
