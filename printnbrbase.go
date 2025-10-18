package piscine

import "github.com/01-edu/z01"

func isBaseValid(base string) bool {
	baseLen := len(base)

	if baseLen < 2 {
		return false
	}

	chars := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if chars[char] {
			return false
		}
		chars[char] = true
	}

	return true
}

func PrintNbrBase(nbr int, base string) {
	if !isBaseValid(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	var digits []rune
	n := int64(nbr)

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	for n > 0 {
		remainder := n % int64(baseLen)
		digits = append(digits, rune(base[remainder]))
		n /= int64(baseLen)
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	result := ""

	for i, s := range strs {
		result += s

		if i < len(strs)-1 {
			result += sep
		}
	}

	return result
}
