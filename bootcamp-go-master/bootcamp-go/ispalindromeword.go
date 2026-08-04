package bootcamp

func IsPalindromeWord(s string) bool {
	r := ""
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			r += string(s[i] + 32)
		} else {
			r += string(s[i])
		}
	}
	for i := 0; i < len(s)/2+1; i++ {
		if (r[i] < 'a' || r[i] > 'z') || (r[i] != r[len(s)-i-1]) {
			return false
		}
	}
	return true
}
