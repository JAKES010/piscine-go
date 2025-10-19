package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var insertStr string
	var order bool
	var mainStr string

	// Parse flags
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if hasPrefix(arg, "--insert=") || hasPrefix(arg, "-i=") {
			// Handle --insert=value or -i=value
			insertStr = extractValue(arg)
		} else if arg == "--insert" || arg == "-i" {
			// Handle --insert value or -i value
			if i+1 < len(args) {
				insertStr = args[i+1]
				i++ // Skip next argument since we used it
			}
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			// This should be the main string (not a flag)
			if mainStr == "" {
				mainStr = arg
			}
		}
	}

	// If no main string found, use empty string
	if mainStr == "" {
		mainStr = ""
	}

	// Apply insert if specified
	if insertStr != "" {
		mainStr = mainStr + insertStr
	}

	// Apply order if specified
	if order {
		mainStr = sortString(mainStr)
	}

	// Print the result
	for _, char := range mainStr {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}

func sortString(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[i] > runes[j] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}
	return string(runes)
}

func printHelp() {
	helpText := []string{
		"--insert",
		"  -i",
		"\t This flag inserts the string into the string passed as argument.",
		"--order",
		"  -o",
		"\t This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for _, line := range helpText {
		for _, char := range line {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}

// Custom hasPrefix function to replace strings.HasPrefix
func hasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

// Custom function to extract value after = sign
func extractValue(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[i+1:]
		}
	}
	return ""
}
