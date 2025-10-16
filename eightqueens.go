package piscine

import (
	"fmt"
)

func isSafe(board [8]int, col int, row int) bool {
	for i := 0; i < col; i++ {
		if board[i] == row {
			return false
		}

		rowDiff := board[i] - row
		if rowDiff < 0 {
			rowDiff = -rowDiff
		}

		if rowDiff == col-i {
			return false
		}
	}
	return true
}

func solve(board [8]int, col int) {
	if col >= 8 {
		for i := 0; i < 8; i++ {
			fmt.Print(board[i])
		}
		fmt.Println()
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func EightQueens() {
	var board [8]int
	solve(board, 0)
}
