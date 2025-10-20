package piscine

func indexInBase(c rune, base string) int {
	for i, b := range base {
		if c == b {
			return i
		}
	}
	return -1
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	decimalValue := 0
	for _, c := range nbr {
		decimalValue = decimalValue*len(baseFrom) + indexInBase(c, baseFrom)
	}

	if decimalValue == 0 {
		return string(baseTo[0])
	}

	result := ""
	for decimalValue > 0 {
		remainder := decimalValue % len(baseTo)
		result = string(baseTo[remainder]) + result
		decimalValue = decimalValue / len(baseTo)
	}

	return result
}
