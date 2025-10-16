package piscine

func RecursivePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	}

	// Recursive step: nb^power = nb * nb^(power-1)
	return nb * RecursivePower(nb, power-1)
}
