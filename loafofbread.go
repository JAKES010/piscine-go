package piscine

func LoafOfBread(str string) string {
	var validChars []rune
	for _, c := range str {
		if c != ' ' {
			validChars = append(validChars, c)
		}
	}

	if len(validChars) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0
	first := true

	for i < len(validChars) {
		if !first {
			result += " "
		}

		end := i + 5
		if end > len(validChars) {
			end = len(validChars)
		}

		for j := i; j < end; j++ {
			result += string(validChars[j])
		}

		i += 5
		if i < len(validChars) {
			i++ // skip one character
		}
		first = false
	}

	return result + "\n"
}
