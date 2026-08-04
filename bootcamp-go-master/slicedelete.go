package bootcamp

func SliceDelete(arr *[]int, low, high int) bool {
	if low < 0 || high > len(*arr) || low >= high {
		return false
	}
	*arr = append((*arr)[:low], (*arr)[high:]...)
	return true
}
