package piscine

func LoafOfBread(str string) string {
	var chars []rune
	for _, char := range str {
		if char != ' ' {
			chars = append(chars, char)
		}
	}

	if len(chars) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0
	first := true

	for i < len(chars) {
		end := i + 5
		if end > len(chars) {
			end = len(chars)
		}

		if !first && i < len(chars) {
			result += " "
		}

		for j := i; j < end; j++ {
			result += string(chars[j])
		}

		i += 6
		first = false
	}

	return result + "\n"
}
