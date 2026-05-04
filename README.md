# ASCII-ART PROJECT (GO)

This project converts text into ASCII art using banner files in Go.

---

# 1. CREATE PROJECT
mkdir ascii-art
cd ascii-art
mkdir ascii banner banners
go mod init ascii-art

# 2. CREATE BANNER PACKAGE
touch banner/banner.go
touch banner/banner_test.go

# 3. BANNER LOADER CODE

File: banner/banner.go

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


# 4. RUN TESTS

go test ./banner

# 5. CREATE BANNER FILES

mkdir banners
nano banners/standard.txt
nano banners/shadow.txt
nano banners/thinkertoy.txt

# 6. CHECK PROJECT FILES

ls

# 7. RUN PROGRAM

go run .

# 8. GIT SETUP

git init
git branch -m main
git add .
git commit -m "Initial commit - banner loader"

# 9. CONNECT TO GITEA

git remote add origin https://learn.zone01kisumu.ke/git/margaapiyo/ascii-art.git


# 10. PUSH TO GITEA

git push -u origin main

# 11. IF PUSH FAILS

git pull origin main --allow-unrelated-histories --no-rebase

git checkout --ours .
git add .
git commit -m "resolve merge conflicts"
git push -u origin main


# 12. FINAL CHECK

git status

PROJECT COMPLETE
