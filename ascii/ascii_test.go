package ascii

import "testing"

func TestGenerateASCII(t *testing.T) {
	// Mock map representing only the character 'A' for simplicity
	mockMap := map[rune] []string{
		'A': {
			" AAA ",
			"A   A",
			"AAAAA",
			"A   A",
			"A   A",
			"     ",
			"     ",
			"     ",
		},
	}

	// test for an empty input
	t.Run("Empty input", func(t *testing.T) {
		got := GenerateASCII("", mockMap)
		if got != "" {
			t.Errorf("Expected empty string, got %q", got)
		}
	})

	// test for a single character 'A'
		t.Run("Single character", func(t *testing.T) {
		got := GenerateASCII("A", mockMap)

		// 8 lines of A expected
		if !strings.Contains(got, "AAAAA") {
			t.Errorf("Output did not contain expected pattern")
		}
	})
}
