package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading from standard input:", err)
			os.Exit(1)
		}
	} else {
		exitStatus := 0

		for _, filename := range args {
			file, err := os.Open(filename)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: open %s: %s\n", filename, err.Error())
				exitStatus = 1
				continue
			}

			_, err = io.Copy(os.Stdout, file)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error reading file content:", filename, err)
				exitStatus = 1
			}

			err = file.Close()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error closing file:", filename, err)
				exitStatus = 1
			}
		}

		if exitStatus != 0 {
			os.Exit(exitStatus)
		}
	}
}
