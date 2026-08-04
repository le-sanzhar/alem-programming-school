package bootcamp

func Some(arr []int, fn func(int) bool) bool {
	for i := 0; i < len(arr); i++ {
		if fn(arr[i]) {
			return true
		}
	}
	return false
}
