package banner

import (
	"os"
	"strings"
)

func LoadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	if len(lines) == 0 {
		return nil, err
	}

	return lines, nil
}


