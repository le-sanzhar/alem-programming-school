package bootcamp

func Every(arr []int, fn func(int) bool) bool {
	for i := 0; i < len(arr); i++ {
		if fn(arr[i]) == false {
			return false
		}
	}
	return true
}
