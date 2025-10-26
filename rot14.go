package piscine

func Rot14(s string) string {
	result := make([]rune, len(s))

	for i, char := range s {
		if char >= 'a' && char <= 'z' {
			result[i] = 'a' + (char-'a'+14)%26
		} else if char >= 'A' && char <= 'Z' {
			result[i] = 'A' + (char-'A'+14)%26
		} else {
			result[i] = char
		}
	}

	return string(result)
}
