package bootcamp

func DigitsOnly(s string) string {
	dig := []rune{}
	al := 0
	for _, r := range s {
		if r >= '1' && r <= '9' {
			dig = append(dig, r)
			al++
		}
	}
	return string(dig)
}
