package piscine

import "strings"

func convertToDecimal(nbr, baseFrom string) int {
	base := len(baseFrom)

	charValue := make(map[rune]int)
	for i, char := range baseFrom {
		charValue[char] = i
	}

	result := 0
	for _, digit := range nbr {
		if val, ok := charValue[digit]; ok {
			result = result*base + val
		} else {
			return 0
		}
	}
	return result
}

func convertFromDecimal(decimal int, baseTo string) string {
	if decimal == 0 {
		return string(baseTo[0])
	}

	base := len(baseTo)
	var result strings.Builder

	for decimal > 0 {
		remainder := decimal % base
		digitChar := baseTo[remainder]

		result.WriteRune(digitChar)
		decimal /= base
	}

	str := result.String()
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	decimalValue := convertToDecimal(nbr, baseFrom)

	return convertFromDecimal(decimalValue, baseTo)
}
