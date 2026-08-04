package bootcamp

func RotN(s string, n int) string {
	result := []rune(s)
	for i, r := range result {
		if r >= 'a' && r <= 'z' {
			result[i] = 'a' + (r-'a'+rune(n))%26
		} else if r >= 'A' && r <= 'Z' {
			result[i] = 'A' + (r-'A'+rune(n))%26
		}
	}
	return string(result)
}
