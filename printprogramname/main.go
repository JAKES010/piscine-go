package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	programPath := os.Args[0]

	programName := filepath.Base(programPath)

	fmt.Println(programName)
}
