package bootcamp

import "github.com/alem-platform/ap"

func PutNumber(n int) {
	var s string
	var sing bool
	if n < 0 {
		sing = true
		n *= -1
	}
	for n != 0 {
		s += string(rune(n%10) + '0')
		n = n / 10
	}

	if sing {
		s += "-"
	}
	for i := len(s) - 1; i >= 0; i-- {
		ap.PutRune(rune(s[i]))
	}
}
