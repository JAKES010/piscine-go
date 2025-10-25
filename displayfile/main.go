package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("File name missing")
		return
	}

	if len(args) > 2 {
		fmt.Println("Too many arguments")
		return
	}

	data, err := os.ReadFile(args[1])
	if err != nil {
		return
	}

	fmt.Print(string(data))
}
