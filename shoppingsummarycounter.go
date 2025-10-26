package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	items := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			if word != "" {
				items[word]++
				word = ""
			}
		} else {
			word += string(str[i])
		}
	}

	if word != "" {
		items[word]++
	}

	return items
}
