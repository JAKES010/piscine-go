package piscine

func Split(s, sep string) []string {
	var result []string
	start := 0
	sepLen := len(sep)
	sLen := len(s)

	if sLen == 0 {
		return []string{""}
	}

	if sepLen == 0 {
		return []string{s}
	}

	for i := 0; i <= sLen-sepLen; {
		isSeparator := true
		for k := 0; k < sepLen; k++ {
			if s[i+k] != sep[k] {
				isSeparator = false
				break
			}
		}

		if isSeparator {
			result = append(result, s[start:i])
			start = i + sepLen
			i = start
		} else {
			i++
		}
	}

	result = append(result, s[start:])

	return result
}
