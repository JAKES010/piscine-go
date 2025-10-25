package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	z01.PrintRune('x')
	z01.PrintRune('=')
	printNumber(points.x)

	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune('=')
	printNumber(points.y)

	z01.PrintRune('\n')
}

func printNumber(n int) {

	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n >= 10 {
		printNumber(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}
