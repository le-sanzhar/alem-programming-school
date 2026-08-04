package bootcamp

func MapEqual(m1 map[string]int, m2 map[string]int) bool {
	if len(m1) != len(m2) {
		return false
	}

	for i, value := range m1 {
		value2, ok2 := m2[i]
		if value != value2 || !ok2 {
			return false
		}
	}
	return true
}
