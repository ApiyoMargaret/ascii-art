package main

import (
	"fmt"
	"os"
	"ascii-art/ascii"
)

func main() {
	// Check command line arguments
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]")
		fmt.Println("Example: go run . 'Hello' standard")
		fmt.Println("Available banners: standard, shadow, thinkertoy")
		os.Exit(1)
	}

	// Get input string
	inputString := os.Args[1]

	// Set default banner
	bannerFileName := "standard"
	
	// Override banner if provided
	if len(os.Args) == 3 {
		bannerFileName = os.Args[2]
	}

	// Validate banner name
	if bannerFileName != "standard" && bannerFileName != "shadow" && bannerFileName != "thinkertoy" {
		fmt.Println("Error: Invalid banner name. Please use: standard, shadow, or thinkertoy")
		os.Exit(1)
	}

	// Generate ASCII art
	asciiArt, err := ascii.GenerateASCII(inputString, bannerFileName)
	if err != nil {
		fmt.Printf("Error generating ASCII art: %v\n", err)
		os.Exit(1)
	}

	// Print result
	fmt.Print(asciiArt)
}
