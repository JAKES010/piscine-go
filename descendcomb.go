package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for i := 99; i > 0; i-- {
		for j := i - 1; j >= 0; j-- {
			if i >= 10 {
				z01.PrintRune(rune(i/10) + '0')
				z01.PrintRune(rune(i%10) + '0')
			} else {
				z01.PrintRune('0')
				z01.PrintRune(rune(i) + '0')
			}

			z01.PrintRune(' ')

			if j >= 10 {
				z01.PrintRune(rune(j/10) + '0')
				z01.PrintRune(rune(j%10) + '0')
			} else {
				z01.PrintRune('0')
				z01.PrintRune(rune(j) + '0')
			}

			if i > 1 || j > 0 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
}
