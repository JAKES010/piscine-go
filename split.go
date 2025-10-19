package piscine

func Split(s, sep string) []string {
	var result []string
	sepLen := len(sep)
	sLen := len(s)
	startIndex := 0

	if sepLen == 0 || sLen == 0 {
		return []string{s}
	}

	for i := 0; i <= sLen-sepLen; i++ {
		if s[i:i+sepLen] == sep {
			result = append(result, s[startIndex:i])

			startIndex = i + sepLen

			i = startIndex - 1
		}
	}

	result = append(result, s[startIndex:])

	return result
}
