package piscine

func Capitalize(s string) string {
	runes := []rune(s)

	startOfWord := true

	for i, r := range runes {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		isAlphanumeric := isLower || isUpper || isDigit

		if isAlphanumeric {
			if startOfWord {
				if isLower {
					runes[i] = r - ('a' - 'A')
				}
				startOfWord = false
			} else {
				if isUpper {
					runes[i] = r + ('a' - 'A')
				}
			}
		} else {
			startOfWord = true
		}
	}

	return string(runes)
}
