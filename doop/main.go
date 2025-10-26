package main

import (
	"os"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, validA := Atoi(os.Args[1])
	op := os.Args[2]
	b, validB := Atoi(os.Args[3])

	if !validA || !validB {
		return
	}

	switch op {
	case "+":
		result := a + b
		if (a > 0 && b > 0 && result < 0) || (a < 0 && b < 0 && result > 0) {
			return
		}
		PrintNumber(result)
	case "-":
		result := a - b
		if (a > 0 && b < 0 && result < 0) || (a < 0 && b > 0 && result > 0) {
			return
		}
		PrintNumber(result)
	case "*":
		result := a * b
		if a != 0 && result/a != b {
			return
		}
		PrintNumber(result)
	case "/":
		if b == 0 {
			PrintString("No division by 0")
			return
		}
		PrintNumber(a / b)
	case "%":
		if b == 0 {
			PrintString("No modulo by 0")
			return
		}
		PrintNumber(a % b)
	default:
		return
	}
}

func Atoi(s string) (int, bool) {
	var result int
	sign := 1
	start := 0

	if s == "" {
		return 0, false
	}

	if s[0] == '-' {
		sign = -1
		start = 1
	} else if s[0] == '+' {
		start = 1
	}

	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		digit := int(s[i] - '0')

		// Check for overflow
		if result > (1<<63-1-digit)/10 {
			return 0, false
		}
		result = result*10 + digit
	}

	return result * sign, true
}

func PrintNumber(n int) {
	if n == 0 {
		os.Stdout.WriteString("0\n")
		return
	}

	if n < 0 {
		os.Stdout.WriteString("-")
		n = -n
	}

	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	os.Stdout.WriteString(string(digits) + "\n")
}

func PrintString(s string) {
	os.Stdout.WriteString(s + "\n")
}
