package bootcamp

func PowRecursion(x int, power int) int {
	if power < 0 {
		return -1
	}
	if power == 0 {
		return 1
	}
	return x * PowRecursion(x, power-1)
}
