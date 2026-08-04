package bootcamp

func SlicePushFront(arr *[]int, values ...int) {
	arr0 := make([]int, len(values)+len(*arr))
	for i, r := range values {
		arr0[i] = r
	}
	for i, r := range *arr {
		arr0[len(values)+i] = r
	}
	*arr = arr0
}
