package main

import (
	"io"
	"os"
)

func printError(msg string) {
	os.Stderr.Write([]byte(msg))
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			printError("Error reading from standard input: " + err.Error() + "\n")
			return
		}
	} else {
		hasError := false

		for _, filename := range args {
			file, err := os.Open(filename)
			if err != nil {
				printError("ERROR: open " + filename + ": " + err.Error() + "\n")
				hasError = true
				continue
			}

			_, err = io.Copy(os.Stdout, file)
			if err != nil {
				printError("Error reading file content: " + filename + " " + err.Error() + "\n")
				hasError = true
			}

			if closeErr := file.Close(); closeErr != nil {
				printError("Error closing file: " + filename + " " + closeErr.Error() + "\n")
				hasError = true
			}
		}

		if hasError {
			return
		}
	}
}
