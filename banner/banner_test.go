package banner

import "testing"

func TestLoadBanner(t *testing.T) {

	lines, err := LoadBanner("../banners/standard.txt")

	if err != nil {
		t.Errorf("failed to load banner: %v", err)
	}

	if len(lines) == 0 {
		t.Errorf("banner file is empty")
	}
}
