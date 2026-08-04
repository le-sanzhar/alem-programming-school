package bootcamp

func IsSorted(arr []int, fn func(int, int) bool) bool {
	for i := 1; i < len(arr)-1; i++ {
		if !fn(arr[i-1], arr[i]) {
			return false
		}
	}
	return true
}
