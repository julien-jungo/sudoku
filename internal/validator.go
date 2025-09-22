package internal

import "errors"

func Validate(board [][]byte) error {
	if len(board) != 9 {
		return errors.New("invalid board size")
	}

	for row := range board {
		if len(board[row]) != 9 {
			return errors.New("invalid board size")
		}

		for col := range board[row] {
			if board[row][col] > 9 {
				return errors.New("invalid board value")
			}
		}
	}

	return nil
}
