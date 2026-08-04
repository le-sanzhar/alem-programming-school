package bootcamp

func Sqrt(x int) int {
	if x < 0 {
		return -1
	}
	for i := 0; i*i <= x; i++ {
		if i*i == x {
			return i
		}
	}
	return -1
}
