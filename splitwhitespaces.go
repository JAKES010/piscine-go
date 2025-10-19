package piscine

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n'
}

func SplitWhiteSpaces(s string) []string {
	var result []string
	start := -1

	for i, r := range s {
		if !isWhitespace(r) {
			if start == -1 {
				// Mark the beginning of a new word
				start = i
			}
		} else {
			if start != -1 {
				// End of a word found, extract it
				result = append(result, s[start:i])
				start = -1 // Reset start for the next word
			}
		}
	}

	// Handle the last word if the string doesn't end with a whitespace
	if start != -1 {
		result = append(result, s[start:])
	}

	return result
}
