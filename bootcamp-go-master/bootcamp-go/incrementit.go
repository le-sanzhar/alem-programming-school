package bootcamp

func IncrementIt(n *int) {
	if n == nil {
		return
	} else {
		*n += 1
	}
}
