package main

import (
	"os"

	"github.com/01-edu/z01"
)

func atoi(s string) int {
	result := 0
	if len(s) == 0 {
		return 0
	}

	if s[0] == '-' || s[0] == '+' {
		return 0
	}

	for _, char := range s {
		if char >= '0' && char <= '9' {
			digit := int(char - '0')
			if result > 2147483647/10 || (result == 2147483647/10 && digit > 7) {
				return 0
			}
			result = result*10 + digit
		} else {
			return 0
		}
	}
	return result
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		return
	}

	isUpper := false
	startIdx := 0

	if args[0] == "--upper" {
		isUpper = true
		startIdx = 1
	}

	for i := startIdx; i < len(args); i++ {
		n := atoi(args[i])

		if n >= 1 && n <= 26 {
			var baseRune rune
			if isUpper {
				baseRune = 'A'
			} else {
				baseRune = 'a'
			}
			z01.PrintRune(baseRune + rune(n) - 1)
		} else {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}
