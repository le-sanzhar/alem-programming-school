package bootcamp

func SliceMatrixRotateN(matrix [][]rune, turns int) {
	n := len(matrix)
	if n == 0 || n != len(matrix[0]) {
		return
	}

	turns = (turns%4 + 4) % 4
	switch turns {
	case 1:
		rotateClockwise(matrix)
	case 2:
		rotate180(matrix)
	case 3:
		rotateCounterClockwise(matrix)
	}
}

func rotateClockwise(matrix [][]rune) {
	n := len(matrix)
	for i := 0; i < n/2; i++ {
		for j := i; j < n-i-1; j++ {
			temp := matrix[i][j]
			matrix[i][j] = matrix[n-1-j][i]
			matrix[n-1-j][i] = matrix[n-1-i][n-1-j]
			matrix[n-1-i][n-1-j] = matrix[j][n-1-i]
			matrix[j][n-1-i] = temp
		}
	}
}

func rotateCounterClockwise(matrix [][]rune) {
	n := len(matrix)
	for i := 0; i < n/2; i++ {
		for j := i; j < n-i-1; j++ {
			temp := matrix[i][j]
			matrix[i][j] = matrix[j][n-1-i]
			matrix[j][n-1-i] = matrix[n-1-i][n-1-j]
			matrix[n-1-i][n-1-j] = matrix[n-1-j][i]
			matrix[n-1-j][i] = temp
		}
	}
}

func rotate180(matrix [][]rune) {
	rotateClockwise(matrix)
	rotateClockwise(matrix)
}
