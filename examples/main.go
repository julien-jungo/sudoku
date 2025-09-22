package main

import (
	"fmt"

	"github.com/julien-jungo/sudoku"
)

func main() {
	board := [][]byte{
		{0, 7, 0, 9, 0, 6, 0, 3, 5},
		{0, 0, 0, 8, 0, 0, 0, 7, 0},
		{0, 5, 6, 4, 0, 3, 0, 8, 0},
		{0, 2, 0, 0, 0, 8, 0, 9, 0},
		{0, 1, 5, 3, 4, 0, 0, 0, 0},
		{6, 0, 0, 0, 0, 0, 5, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 4, 0},
		{0, 0, 8, 7, 0, 0, 0, 0, 2},
		{0, 0, 4, 0, 1, 9, 3, 5, 0},
	}

	solution, err := sudoku.Solve(board)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	sudoku.Print(solution)
}
