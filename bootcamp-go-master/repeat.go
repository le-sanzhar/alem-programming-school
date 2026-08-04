package bootcamp

func Repeat(s string, count int) string {
	conc := ""
	if count <= 0 {
		return conc
	}
	for i := 0; i < count; i++ {
		for _, r := range s {
			conc += string(r)
		}
	}
	return conc
}
