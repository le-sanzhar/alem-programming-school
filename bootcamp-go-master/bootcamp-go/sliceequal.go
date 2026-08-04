package bootcamp

func SliceEqual(arr1, arr2 []int) bool {
	if len(arr1) != len(arr2) {
		return false
	}
	for i := 0; i < len(arr1); i++ {
		if arr1[i] == arr2[i] {
			continue
		} else {
			return false
		}
	}
	return true
}
