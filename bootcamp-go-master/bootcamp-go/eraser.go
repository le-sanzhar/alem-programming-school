package bootcamp

func Eraser(s string) string {
	result := ""
	for _, r := range s {
		if r != '<' {
			result += string(r)
		} else if len(result) > 0 {
			result = result[:len(result)-1]
		}
	}
	return result
}
