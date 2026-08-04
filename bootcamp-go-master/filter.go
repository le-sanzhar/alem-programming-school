package bootcamp

func Filter(arr []int, fn func(int) bool) []int {
	var arr2 []int
	for _, r := range arr {
		if fn(r) {
			arr2 = append(arr2, r)
		}
	}
	return arr2
}
