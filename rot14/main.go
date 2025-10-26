package piscine

func Rot14(s string) string {
	result := make([]rune, 0, len(s))

	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			shiftedRune := 'a' + (r-'a'+14)%26
			result = append(result, shiftedRune)
		} else if r >= 'A' && r <= 'Z' {
			shiftedRune := 'A' + (r-'A'+14)%26
			result = append(result, shiftedRune)
		} else {
			result = append(result, r)
		}
	}

	return string(result)
}
