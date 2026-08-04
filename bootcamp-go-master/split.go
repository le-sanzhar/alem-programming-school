package bootcamp

func Split(s string, sep string) []string {
	if sep == "" {
		result := make([]string, len(s))
		for i, r := range s {
			result[i] = string(r)
		}
		return result
	}
	var slcword []string
	start := 0
	for i := 0; i < len(s); i++ {
		if len(s)-i >= len(sep) && s[i:i+len(sep)] == sep {
			slcword = append(slcword, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	slcword = append(slcword, s[start:])
	return slcword
}
