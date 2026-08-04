package bootcamp

func MapMerge(m1 map[string]int, m2 map[string]int) map[string]int {
	a := make(map[string]int)
	for i, r := range m1 {
		a[i] = r
	}
	for i, r := range m2 {
		a[i] = r
	}
	return a
}
