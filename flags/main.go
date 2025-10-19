package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// printHelp prints the required help message format.
func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

// sortString sorts a string alphabetically (ASCII order)
func sortString(s string) string {
	r := []rune(s)
	sort.Slice(r, func(i, j int) bool {
		return r[i] < r[j]
	})
	return string(r)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	insertValue := ""
	isOrdered := false
	mainString := ""
	foundHelp := false

	// Step 1: Parse arguments and flags
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			foundHelp = true
			break
		}

		if strings.HasPrefix(arg, "--insert=") {
			insertValue = strings.TrimPrefix(arg, "--insert=")
		} else if strings.HasPrefix(arg, "-i=") {
			insertValue = strings.TrimPrefix(arg, "-i=")
		} else if arg == "--order" || arg == "-o" {
			isOrdered = true
		} else {
			// Assume the last non-flag argument is the main string
			mainString = arg
		}
	}

	if foundHelp {
		printHelp()
		return
	}

	// If no main string was found, but flags were, we still only print the help if there are no arguments
	// The problem examples imply that if a flag is present but no string is targeted, we don't crash,
	// but the rules state to print help if no arguments exist. Given the examples:
	// $ go run . --insert=4321 asdad -> asdad4321 (mainString="asdad")
	// $ go run . asdad -> asdad (mainString="asdad")
	// The core logic is to modify the `mainString`. If `mainString` is empty, nothing happens unless help was requested.
	// Since we already handled `len(args) == 0` and `--help`, we proceed with string manipulation.

	// Step 2: Insert the string
	result := mainString + insertValue

	// Step 3: Order the resulting string if the flag was set
	if isOrdered {
		result = sortString(result)
	}

	fmt.Println(result)
}
