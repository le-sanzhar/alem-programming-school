package bootcamp

func SliceUnion(slices ...[]int) []int {
	UnionSlice := make([]int, 0)
	for _, slice := range slices {
		for i := 0; i < len(slice); i++ {
			if isUnique(UnionSlice, slice[i]) {
				UnionSlice = append(UnionSlice, slice[i])
			}
		}
	}
	return UnionSlice
}

func isUnique(arr []int, element int) bool {
	for _, val := range arr {
		if val == element {
			return false
		}
	}
	return true
}
