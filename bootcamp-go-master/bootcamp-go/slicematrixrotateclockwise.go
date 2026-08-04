package bootcamp

func SliceMatrixRotateClockwise(matrix [][]rune) {
	n := len(matrix)
	if n == len(matrix[0]) {
		RotatedMatrix := make([][]rune, len(matrix))
		for i := 0; i < len(matrix); i++ {
			RotatedMatrix[i] = make([]rune, len(matrix))
		}

		for i := 0; i < len(matrix); i++ {
			for j := 0; j < len(matrix); j++ {
				RotatedMatrix[i][j] = matrix[n-1-j][i]
			}
		}

		for i := 0; i < len(matrix); i++ {
			for j := 0; j < len(matrix); j++ {
				matrix[i][j] = RotatedMatrix[i][j]
			}
		}
	}
}
