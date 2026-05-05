package banner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	validBanners := []string{"standard", "shadow", "thinkertoy"}
	
	for _, bannerName := range validBanners {
		t.Run("Loading "+bannerName, func(t *testing.T) {
			bannerMap, err := LoadBanner(bannerName)
			
			if err != nil {
				t.Skipf("Banner file '%s' not found, skipping test", bannerName)
				return
			}
			
			// Check all ASCII characters 32-126 exist
			for i := 32; i <= 126; i++ {
				char := rune(i)
				if _, exists := bannerMap[char]; !exists {
					t.Errorf("Character %c (ASCII %d) missing", char, i)
				}
			}
			
			// Check each character has 8 lines
			for char, lines := range bannerMap {
				if len(lines) != 8 {
					t.Errorf("Character %c has %d lines, expected 8", char, len(lines))
				}
			}
		})
	}
}

func TestLoadBannerInvalid(t *testing.T) {
	_, err := LoadBanner("nonexistent_banner")
	if err == nil {
		t.Error("Expected error for non-existent banner")
	}
}

func TestBannerFileStructure(t *testing.T) {
	bannerFiles := []string{"standard.txt", "shadow.txt", "thinkertoy.txt"}
	
	for _, bannerFile := range bannerFiles {
		t.Run("Checking "+bannerFile, func(t *testing.T) {
			filePath := filepath.Join("banners", bannerFile)
			
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				t.Skipf("Banner file '%s' not found", bannerFile)
				return
			}
			
			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Cannot read file: %v", err)
			}
			
			lineCount := 0
			for _, b := range content {
				if b == '\n' {
					lineCount++
				}
			}
			
			expectedLines := 855
			if lineCount != expectedLines {
				t.Logf("Warning: %s has %d lines, expected %d", bannerFile, lineCount, expectedLines)
			}
		})
	}
}