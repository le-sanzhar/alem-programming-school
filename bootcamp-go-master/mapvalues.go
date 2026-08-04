package bootcamp

func MapValues(m map[string]int) []int {
	array := make([]int, 0, len(m))
	for _, r := range m {
		array = append(array, r)
	}
	return array
}
