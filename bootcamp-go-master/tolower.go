package bootcamp

func ToLower(s string) string {
	lower := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		lower += string(r)
	}
	return lower
}
