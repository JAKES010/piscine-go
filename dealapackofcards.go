package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := len(deck) / players

	for i := 0; i < players; i++ {
		start := i * cardsPerPlayer
		end := start + cardsPerPlayer

		fmt.Printf("Player %d: ", i+1)
		for j := start; j < end; j++ {
			fmt.Print(deck[j])
			if j < end-1 {
				fmt.Print(", ")
			}
		}
		fmt.Println()
	}
}
