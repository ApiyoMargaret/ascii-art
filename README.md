# ASCII Art Generator

A Go program that converts text into graphic ASCII art representation. Supports multiple banner styles and handles special characters, numbers, spaces, and newlines.

## Features

- Three banner styles: `standard`, `shadow`, `thinkertoy`
- Handles letters, numbers, spaces, special characters
- Supports newline escape sequences (`\n`)
- Command-line interface with banner selection

## Installation

```bash
git clone https://learn.zone01kisumu.ke/git/margaapiyo/ascii-art.git
cd ascii-art
Ensure banner files are in the banners/ directory:

text
banners/
├── standard.txt
├── shadow.txt
└── thinkertoy.txt
Usage
bash
# Basic usage (default standard banner)
go run . "Hello"

# With specific banner
go run . "Hello" shadow
go run . "Hello" thinkertoy

# With newlines
go run . "Hello\nWorld" standard

# Empty input (no output)
go run . ""

# View line endings
go run . "Hello" | cat -e
Arguments
Argument	Description	Required	Default
STRING	Text to convert	Yes	-
BANNER	Banner style	No	standard
Examples
Input: "Hello"
text
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
Input: "Hello\nWorld"
text
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
 _______   _                    
|__   __| | |                   
   | |    | |__     ___   _ __  
   | |    |  _ \   / _ \ | '__| 
   | |    | | | | |  __/ | |    
   |_|    |_| |_|  \___| |_|    
                                
                                
Input: "123!@#"
text
     _  _     _   _  _   _   _ 
 _  | || |   | | | || | | | | |
/ | | || |_  | | | || | | | | |
| | |__   _| | | | || | | | | |
| |    | |   | | | || | | | | |
|_|    |_|   |_| |_||_| |_| |_|
                                
                                
Project Structure
text
ascii-art/
├── main.go          # Entry point, argument handling
├── ascii.go         # ASCII art generation logic
├── banner.go        # Banner file reading/parsing
├── main_test.go     # Tests for argument validation
├── ascii_test.go    # Tests for generation logic
├── banner_test.go   # Tests for file operations
├── go.mod           # Go module definition
├── README.md        # Documentation
└── banners/         # Banner template files
    ├── standard.txt
    ├── shadow.txt
    └── thinkertoy.txt
Testing
bash
# Run all tests
go test -v

# Run benchmarks
go test -bench=.

# Run with coverage
go test -cover
Banner Format
Each banner file contains printable ASCII characters (32-126):

Each character uses 8 lines of ASCII art

Characters separated by 1 empty line

Total: 95 characters × 9 lines = 855 lines per file

Error Handling
Error	Handling
No arguments	Display usage instructions
Invalid banner name	Show error and exit
Missing banner file	Return descriptive error
Requirements
Go 1.21 or higher

Banner files in banners/ directory

Author
margaapiyo - Zone01 Git

License
Educational project for Zone01 Kisumu curriculum