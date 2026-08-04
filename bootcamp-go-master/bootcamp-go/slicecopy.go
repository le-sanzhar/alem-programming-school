package bootcamp

func SliceCopy(dst, src []int) {
	for i, r := range src {
		if i < len(dst) {
			dst[i] = r
		} else {
			break
		}
	}
}
