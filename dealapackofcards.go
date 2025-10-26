package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	for player := 0; player < 4; player++ {
		start := player * 3
		end := start + 3

		fmt.Printf("Player %d: ", player+1)
		for i := start; i < end; i++ {
			fmt.Printf("%d", deck[i])
			if i < end-1 {
				fmt.Printf(", ")
			}
		}
		fmt.Printf("\n")
	}
}
