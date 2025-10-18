package piscine

func ToLower(s string) string {
	result := []rune(s)
	for i, char := range result {
		// Check if the rune is an uppercase ASCII letter
		if char >= 'A' && char <= 'Z' {
			// Convert to lowercase by adding the difference between 'a' and 'A'
			result[i] = char + ('a' - 'A')
		}
	}
	return string(result)
}
