package sudoku

import (
	"github.com/julien-jungo/sudoku/internal"
)

func Solve(board [][]byte) ([][]byte, error) {
	if err := internal.Validate(board); err != nil {
		return nil, err
	}

	solution := make([][]byte, 9)

	for row := range 9 {
		solution[row] = make([]byte, 9)
		copy(solution[row], board[row])
	}

	if err := internal.Solve(solution, 0, 0); err != nil {
		return nil, err
	}

	return solution, nil
}

func Print(board [][]byte) error {
	if err := internal.Validate(board); err != nil {
		return err
	}

	internal.Print(board)

	return nil
}
