package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	// Start the recursive generation
	generateCombination(n, 0, 0, make([]int, n))
	z01.PrintRune('\n')
}

func generateCombination(n int, position int, start int, current []int) {
	// If we've filled all positions, print the combination
	if position == n {
		printCombination(current)
		if !isLastCombination(current) {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	// Try all possible digits for current position
	// Each digit must be greater than previous digits
	for digit := start; digit <= 9; digit++ {
		current[position] = digit
		generateCombination(n, position+1, digit+1, current)
	}
}

func printCombination(comb []int) {
	for _, digit := range comb {
		z01.PrintRune(rune('0' + digit))
	}
}

func isLastCombination(comb []int) bool {
	// Check if this is the last combination
	// Last combination is when digits are 9-n+1, 9-n+2, ..., 9
	n := len(comb)
	for i := 0; i < n; i++ {
		if comb[i] != 9-n+1+i {
			return false
		}
	}
	return true
}
