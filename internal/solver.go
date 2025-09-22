package internal

import "errors"

func Solve(board [][]byte, row int, col int) error {
	nextRow, nextCol, hasNext := next(row, col)

	if board[row][col] != 0 {
		if !hasNext {
			return nil
		}

		return Solve(board, nextRow, nextCol)
	}

	prevVal := board[row][col]

	used := make([]bool, 10)

	for tmpRow := range 9 {
		used[board[tmpRow][col]] = true
	}

	for tmpCol := range 9 {
		used[board[row][tmpCol]] = true
	}

	startRow := (row / 3) * 3
	startCol := (col / 3) * 3

	for tmpRow := startRow; tmpRow < startRow+3; tmpRow++ {
		for tmpCol := startCol; tmpCol < startCol+3; tmpCol++ {
			used[board[tmpRow][tmpCol]] = true
		}
	}

	for val := byte(1); val <= 9; val++ {
		if used[val] {
			continue
		}

		board[row][col] = val

		if !hasNext {
			return nil
		}

		if err := Solve(board, nextRow, nextCol); err == nil {
			return nil
		}
	}

	board[row][col] = prevVal

	return errors.New("no solution")
}

func next(row, col int) (int, int, bool) {
	if col+1 < 9 {
		return row, col + 1, true
	}

	if row+1 < 9 {
		return row + 1, 0, true
	}

	return -1, -1, false
}
