package bootcamp

func RepeatEcho(s string) string {
	var decode func(s string) string
	decode = func(s string) string {
		n := len(s)
		result := ""
		i := 0
		for i < n {
			if isDigit(s[i]) {
				start := i
				for i < n && isDigit(s[i]) {
					i++
				}
				num := 0
				for j := start; j < i; j++ {
					num = num*10 + int(s[j]-'0')
				}
				if i < n && s[i] == '(' {
					balance := 1
					i++
					start = i
					for i < n && balance > 0 {
						if s[i] == '(' {
							balance++
						} else if s[i] == ')' {
							balance--
						}
						i++
					}
					sub := decode(s[start : i-1])
					for k := 0; k < num; k++ {
						result += sub
					}
				}
			} else {
				result += string(s[i])
				i++
			}
		}
		return result
	}
	return decode(s)
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
