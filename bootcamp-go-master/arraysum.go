package bootcamp

func ArraySum(arr [20]int) int {
	sum := 0
	for _, num := range arr {
		sum += num
	}
	return sum
}
