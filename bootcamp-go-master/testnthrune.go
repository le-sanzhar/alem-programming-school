package bootcamp

func TestNthRune(fn func(s string, n int) rune) bool {
	test := []struct {
		s        string
		n        int
		expected rune
	}{
		{"hello", 1, 'h'},
		{"world", 5, 'd'},
	}
	for _, r := range test {
		result := fn(r.s, r.n)
		if result != r.expected {
			return false
		}
	}
	return true
}
