package bootcamp

func Find(arr []int, fn func(int) bool) *int {
	for _, r := range arr {
		if fn(r) {
			return &r
		}
	}
	return nil
}
