package bootcamp

func MapDeleteIf(m map[string]int, fn func(int) bool) {
	for k := range m {
		if fn(m[k]) {
			delete(m, k)
		}
	}
}
