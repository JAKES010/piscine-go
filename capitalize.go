package piscine

import "unicode"

func Capitalize(s string) string {
	runes := []rune(s)

	startOfWord := true

	for i, r := range runes {
		isAlphanumeric := unicode.IsLetter(r) || unicode.IsDigit(r)

		if isAlphanumeric {
			if startOfWord {
				runes[i] = unicode.ToUpper(r)
				startOfWord = false
			} else {
				runes[i] = unicode.ToLower(r)
			}
		} else {
			startOfWord = true
		}
	}

	return string(runes)
}
