package bootcamp

func MapKeys(m map[string]int) []string {
	array := make([]string, 0, len(m))
	for key := range m {
		array = append(array, key)
	}
	return array
}
