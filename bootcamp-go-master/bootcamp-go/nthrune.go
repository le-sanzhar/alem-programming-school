package bootcamp

func NthRune(s string, n int) rune {
	if len(s) == 0 || n < 0 || n >= len([]rune(s)) {
		return rune(0)
	}
	runes := []rune(s)
	return runes[n]
}
