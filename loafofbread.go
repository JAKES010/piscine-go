package piscine

func LoafOfBread(str string) string {
	var nonSpaceChars []rune
	for _, char := range str {
		if char != ' ' {
			nonSpaceChars = append(nonSpaceChars, char)
		}
	}

	if len(nonSpaceChars) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	skipNext := false

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue
		}

		if skipNext {
			skipNext = false
			continue
		}

		result += string(str[i])
		count++

		if count == 5 {
			if i+1 < len(str) {
				result += " "
			}
			count = 0
			skipNext = true
		}
	}

	if result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	return result + "\n"
}
