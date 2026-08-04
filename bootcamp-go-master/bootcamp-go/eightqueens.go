package bootcamp

func EightQueens() [][]int {
	var solutions [][]int
	board := make([]int, 8)

	IsValid := func(row, col int) bool {
		for r := 0; r < row; r++ {
			c := board[r]
			if c == col || r-c == row-col || r+c == row+col {
				return false
			}
		}
		return true
	}

	ConvertToSolution := func(board []int) []int {
		solution := make([]int, 8)
		for i := 0; i < 8; i++ {
			solution[i] = board[i] + 1
		}
		return solution
	}

	var PlaceQueen func(int)
	PlaceQueen = func(row int) {
		if row == 8 {
			solutions = append(solutions, ConvertToSolution(board))
			return
		}

		for col := 0; col < 8; col++ {
			if IsValid(row, col) {
				board[row] = col
				PlaceQueen(row + 1)
			}
		}
	}

	PlaceQueen(0)

	return solutions
}
