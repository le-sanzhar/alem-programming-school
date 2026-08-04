package bootcamp

func SliceGetClone(src []int) []int {
	srcd := make([]int, len(src), cap(src))
	for i, r := range src {
		srcd[i] = r
	}
	return srcd
}
