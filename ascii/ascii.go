package ascii

import (
	"ascii-art/banner"
	"fmt"
	"strings"
)

func GenerateASCII(input string, bannerName string) (string, error) {
	if input == "" {
		return "", nil
	}

	// Loads from banners/standard.txt, etc.
	filePath := "banners/" + bannerName + ".txt"
	bannerMap, err := banner.LoadBanner(filePath)
	if err != nil {
		return "", err
	}

	if input == "\\n" {
		return "\n", nil
	}

	parts := strings.Split(input, "\\n")
	var result strings.Builder

	for _, part := range parts {
		if part == "" {
			result.WriteString("\n")
			continue
		}

		for line := 0; line < 8; line++ {
			for _, char := range part {
				idx := int(char)
				if idx >= 0 && idx < len(bannerMap) {
					lines := bannerMap[idx]
					result.WriteByte(lines[line])
				} else {
					return "", fmt.Errorf("character %q not found", char)
				}
			}
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
