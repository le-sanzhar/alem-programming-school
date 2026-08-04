package bootcamp

func Trim(s string) string {
	det1 := 0
	det2 := len(s) - 1
	for det1 <= det2 && s[det1] == ' ' {
		det1++
	}
	for det2 >= det1 && s[det2] == ' ' {
		det2--
	}
	if det1 > det2 {
		return ""
	}
	return s[det1 : det2+1]
}
