package banner

import (
	"bufio"
	"fmt"
	"os"
)

// LoadBanner reads banner file and returns map[rune][]string
func LoadBanner(bannerName string) (map[rune][]string, error) {
	// Build file path
	filePath := fmt.Sprintf("banners/%s.txt", bannerName)

	// Open file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open banner file '%s': %v", bannerName, err)
	}
	defer file.Close()

	// Read file line by line
	scanner := bufio.NewScanner(file)
	var fileLines []string
	
	for scanner.Scan() {
		fileLines = append(fileLines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading banner file: %v", err)
	}

	// Create map for characters
	charArtMap := make(map[rune][]string)

	// Parse banner file (ASCII 32 to 126)
	currentASCIICode := 32
	linePosition := 0

	for currentASCIICode <= 126 {
		if linePosition+8 > len(fileLines) {
			break
		}

		// Extract 8 lines for current character
		characterLines := make([]string, 8)
		for i := 0; i < 8; i++ {
			characterLines[i] = fileLines[linePosition+i]
		}

		// Store in map
		charArtMap[rune(currentASCIICode)] = characterLines

		currentASCIICode++
		linePosition += 9 // Skip 8 lines + 1 empty line
	}

	return charArtMap, nil
}
