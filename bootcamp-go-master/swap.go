package bootcamp

func Swap(a, b *int) {
	if a == nil || b == nil {
		return
	} else {
		temp := *a
		*a = *b
		*b = temp
	}
}
