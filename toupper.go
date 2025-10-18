package piscine

func ToUpper(s string) string {
	result := []rune(s)
	for i, char := range result {
		// Check if the rune is a lowercase ASCII letter
		if char >= 'a' && char <= 'z' {
			// Convert to uppercase by subtracting the difference between 'a' and 'A'
			result[i] = char - ('a' - 'A')
		}
	}
	return string(result)
}
