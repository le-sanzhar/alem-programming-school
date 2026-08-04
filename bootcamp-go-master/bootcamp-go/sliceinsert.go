package bootcamp

func SliceInsert(arr *[]int, idx int, values ...int) bool {
	if idx < 0 || idx > len(*arr) {
		return false
	}
	*arr = append((*arr)[:idx], append(values, (*arr)[idx:]...)...)
	return true
}
