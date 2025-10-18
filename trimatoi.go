package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	hasDigit := false
	for _, char := range s {
		isDigit := char >= '0' && char <= '9'

		if isDigit {
			hasDigit = true
			digitValue := int(char - '0')
			result = result*10 + digitValue
		} else if !hasDigit {
			if char == '-' {
				sign = -1
			} else if char == '+' {
				continue
			}
		}
	}

	return result * sign
}
