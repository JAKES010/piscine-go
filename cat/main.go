package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func PrintError(s string) {
	os.Stderr.Write([]byte(s))
}

func Cat(r io.Reader, w io.Writer) error {
	_, err := io.Copy(w, r)
	return err
}

func main() {
	filenames := os.Args[1:]
	hadError := false

	if len(filenames) == 0 {
		if err := Cat(os.Stdin, os.Stdout); err != nil && err != io.EOF {
			PrintError("Error reading from stdin: " + err.Error() + "\n")
			hadError = true
		}
	} else {
		for _, filename := range filenames {
			// Use an anonymous function (closure) to scope the defer f.Close()
			if err := func() error {
				f, err := os.Open(filename)
				if err != nil {
					PrintError("ERROR: " + err.Error() + "\n")
					return err
				}

				// Defer now runs when this anonymous function returns
				defer f.Close()

				if err := Cat(f, os.Stdout); err != nil {
					PrintError("Error copying file content: " + err.Error() + "\n")
					return err
				}
				return nil
			}(); err != nil {
				hadError = true
			}
		}
	}

	if hadError {
		os.Exit(1)
	}
}
