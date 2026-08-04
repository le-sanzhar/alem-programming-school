package bootcamp

func Atoi(s string) int {
	result := 0
	sign := 1
	i := 0
	if len(s) == 0 {
		return 0
	}
	if s[0] == '-' {
		sign = -1
		i++

	} else if s[0] == '+' {
		i++
	}
	for ; i < len(s); i++ {
		dig := int(s[i] - '0')
		if dig < 0 || dig > 9 {
			return 0
		}
		result = result*10 + dig
	}
	return sign * result
}
