package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		z01.PrintRune('-')
		if n == -9223372036854775808 { // handle min int
			PrintNbr(922337203685477580) // print all but last digit
			z01.PrintRune('8')           // last digit
			return
		}
		n = -n
	}
	printDigits(n)
}

func printDigits(n int) {
	if n == 0 {
		return
	}
	printDigits(n / 10)
	z01.PrintRune('0' + rune(n%10))
}
