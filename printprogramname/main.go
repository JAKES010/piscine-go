package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programPath := os.Args[0]
	programName := programPath

	lastSlashIndex := -1

	for i, r := range programPath {
		if r == '/' {
			lastSlashIndex = i
		}
	}

	if lastSlashIndex != -1 {
		programName = programPath[lastSlashIndex+1:]
	}

	for _, char := range programName {
		z01.PrintRune(char)
	}

	z01.PrintRune('\n')
}
