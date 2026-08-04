package bootcamp

func ToUpper(s string) string {
	upper := ""
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		upper += string(r)
	}
	return upper
}
