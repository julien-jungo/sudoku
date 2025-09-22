package internal

import "fmt"

const LINE = "+-------+-------+-------+"

func Print(board [][]byte) {
	for row := range board {
		if row%3 == 0 {
			fmt.Println(LINE)
		}

		for col := range board[row] {
			if col%3 == 0 {
				fmt.Print("| ")
			}

			if board[row][col] == 0 {
				fmt.Print(". ")
			} else {
				fmt.Print(board[row][col], " ")
			}
		}

		fmt.Println("|")
	}

	fmt.Println(LINE)
}
