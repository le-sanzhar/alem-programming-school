package bootcamp

func MapClone(m map[string]int) map[string]int {
	a := make(map[string]int)
	for i, r := range m {
		a[i] = r
	}
	return a
}
