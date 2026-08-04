package bootcamp

func CountWords(s string) map[string]int {
	a := []string{}
	m := make(map[string]int)
	word := ""
	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && r != ' ' {
			continue
		}
		if r >= 'a' && r <= 'z' {
			word += string(r)
		}
		if r >= 'A' && r <= 'Z' {
			r = r + 32
			word += string(r)
		}
		if r == ' ' {
			a = append(a, word)
			word = ""
		}
	}
	a = append(a, word)
	for _, words := range a {
		m[words]++
	}
	return m
}
