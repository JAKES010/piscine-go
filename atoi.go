package piscine

func Atoi(s string) int {
	if s == "" {
		return 0
	}

	sign := 1
	result := 0

	for i, char := range s {
		if i == 0 {
			if char == '-' {
				sign = -1
				continue
			} else if char == '+' {
				continue
			}
		}

		if char < '0' || char > '9' {
			return 0
		}

		result = result*10 + int(char-'0')
	}

	return result * sign
}
