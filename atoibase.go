package piscine

func AtoiBase(s string, base string) int {
	baseLen := len(base)

	if baseLen < 2 {
		return 0
	}

	charValues := make(map[rune]int)
	for i, char := range base {
		if char == '+' || char == '-' {
			return 0
		}
		if _, exists := charValues[char]; exists {
			return 0
		}
		charValues[char] = i
	}

	if len(s) == 0 {
		return 0
	}

	result := 0
	for _, char := range s {
		value, exists := charValues[char]
		if !exists {
			return 0
		}

		result = result*baseLen + value
	}

	return result
}
