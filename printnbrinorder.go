package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}

	if n == 0 {
		z01.PrintRune('0')
		return
	}

	counts := [10]int{}
	tempN := n

	for tempN > 0 {
		digit := tempN % 10
		counts[digit]++
		tempN /= 10
	}

	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < counts[digit]; i++ {
			z01.PrintRune(rune('0' + digit))
		}
	}
}
