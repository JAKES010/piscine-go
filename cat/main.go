package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		copyStdinToStdout()
		return
	}
	for _, fileName := range os.Args[1:] {
		f, err := os.Open(fileName)
		if err != nil {
			printError("ERROR: open " + fileName + ": no such file or directory\n")
			os.Exit(1)
		}
		io.Copy(os.Stdout, f)
		f.Close()
	}
}

func copyStdinToStdout() {
	buf := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(buf)
		if n > 0 {
			os.Stdout.Write(buf[:n])
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			break
		}
	}
}

func printError(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
