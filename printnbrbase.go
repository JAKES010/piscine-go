package piscine

import "github.com/01-edu/z01"

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}

		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)
	baseRunes := []rune(base)

	if nbr == 0 {
		z01.PrintRune(baseRunes[0])
		return
	}

	isNegative := false
	if nbr < 0 {
		isNegative = true
		z01.PrintRune('-')
	}

	var result []rune

	n := nbr
	if !isNegative {
		n = -n
	}

	for n != 0 {
		digitValue := -(n % baseLen)

		result = append(result, baseRunes[digitValue])

		n /= baseLen
	}

	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}
