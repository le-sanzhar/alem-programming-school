package bootcamp

func RomanToInt(s string) int {
	m := map[byte]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	var integer int

	for i := 0; i < len(s); i++ {
		value := m[s[i]]
		if i+1 < len(s) && value < m[s[i+1]] {
			integer -= value
		} else {
			integer += value
		}
	}

	return integer
}
