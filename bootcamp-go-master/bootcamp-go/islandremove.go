package bootcamp

func IslandRemove(matrix [][]int, col, row int) {
	if row < 0 || row >= len(matrix) || col < 0 || col >= len(matrix[0]) || matrix[row][col] == 0 {
		return
	}

	matrix[row][col] = 0

	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for _, dir := range directions {
		newRow, newCol := row+dir[0], col+dir[1]
		IslandRemove(matrix, newCol, newRow)
	}
}
