package bootcamp

func SliceConcat(slices ...[]int) []int {
	Len := 0
	for _, r := range slices {
		Len += len(r)
	}
	conc := make([]int, Len)
	ind := 0
	for _, r := range slices {
		for _, j := range r {
			conc[ind] = j
			ind++
		}
	}
	return conc
}
