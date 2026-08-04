package bootcamp

func Concat(s ...string) string {
	conc := ""
	for _, str := range s {
		conc += str
	}
	return conc
}
