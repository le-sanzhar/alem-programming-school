package bootcamp

func SliceClone(src, dst *[]int) {
	*dst = make([]int, len(*src), cap(*src))
	for i := 0; i < len(*src); i++ {
		(*dst)[i] = (*src)[i]
	}
}
