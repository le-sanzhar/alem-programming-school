package bootcamp

func ArraySlice(arr [20]int, low int, high int) []int {
	if low >= 0 && high <= len(arr) && low <= high {
		return arr[low:high]
	}
	return []int{}
}
