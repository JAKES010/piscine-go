package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := len(deck) / 4

	for player := 0; player < 4; player++ {
		start := player * cardsPerPlayer
		end := start + cardsPerPlayer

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
