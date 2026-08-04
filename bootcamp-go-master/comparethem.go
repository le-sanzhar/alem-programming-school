package bootcamp

func CompareThem(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}

	return *a == *b
}
