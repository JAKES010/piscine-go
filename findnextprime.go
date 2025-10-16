package piscine

func FindNextPrime(nb int) int {
	// Base case: 2 is the smallest prime number
	if nb <= 2 {
		return 2
	}

	current := nb
	for {
		is_prime := true

		// 1 is not a prime number
		if current <= 1 {
			is_prime = false
		} else if current%2 == 0 {
			// Skip even numbers, but handle 2 (though current will be > 2 here)
			is_prime = false
		} else {
			// Optimized check: only check odd divisors up to the square root
			for i := 3; i*i <= current; i += 2 {
				if current%i == 0 {
					is_prime = false
					break
				}
			}
		}

		if is_prime {
			return current
		}

		// Move to the next number
		current++
	}
}
