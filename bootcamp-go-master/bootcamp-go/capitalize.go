package bootcamp

func Capitalize(s string) string {
	if s[0] >= 'a' && s[0] <= 'z' {
		s = s[:0] + string(s[0]-32) + s[1:]
	}
	for i := 1; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			s = s[:i] + string(s[i]+32) + s[i+1:]
		}
	}
	for i := 1; i < len(s); i++ {
		if s[i] == ' ' {
			s = s[:i+1] + string(s[i+1]-32) + s[i+2:]
		}
	}
	return s
}
