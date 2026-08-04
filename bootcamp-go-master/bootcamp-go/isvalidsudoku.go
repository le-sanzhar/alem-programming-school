package bootcamp

func ValidSudoku(n [9][9]int) bool {
	for i := 0; i < 9; i++ {
		sum := 0
		for j := 0; j < 9; j++ {
			sum += n[i][j]
		}
		if sum != 45 {
			return false
		}
	}
	for i := 0; i < 9; i++ {
		sum := 0
		for j := 0; j < 9; j++ {
			sum += n[j][i]
		}
		if sum != 45 {
			return false
		}
	}
	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			sum := 0
			for i := 3 * x; i < 3*x+3; i++ {
				for j := 3 * y; j < 3*y+3; j++ {
					sum += n[i][j]
				}
			}
			if sum != 45 {
				return false
			}
		}
	}
	return true
}
