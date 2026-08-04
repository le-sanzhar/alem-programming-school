package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func atoi(s string) int {
	n := 0
	s0 := s
	if s[0] == '-' || s[0] == '+' {
		s = s[1:]
	}
	for _, ch := range []byte(s) {
		ch -= '0'
		if ch > 9 {
			return 0
		}
		n = 10*n + int(ch)
	}
	if s0[0] == '-' {
		n = -n
	}
	return n
}

func PutNumber(n int) {
	a := n % 10
	n /= 10
	if n == 0 {
		ap.PutRune(rune(a + 48))
		return
	}
	PutNumber(n)
	ap.PutRune(rune(a + 48))
}

func IsNumeric(s string) bool {
	for i, r := range s {
		if !(r >= 48 && r <= 57) {
			if i == 0 && (r == '-' || r == '+') {
				continue
			}
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) != 2 {
		return
	}
	var n int
	if IsNumeric(os.Args[1]) {
		n = atoi(os.Args[1])
	} else {
		return
	}
	if n == 1 {
		PutNumber(n)
		ap.PutRune('\n')
		return
	}
	for {
		PutNumber(n)
		ap.PutRune('\n')
		if n%2 == 0 {
			n /= 2
		} else {
			n = n*3 + 1
		}
		if n == 1 {
			PutNumber(1)
			ap.PutRune('\n')
			return
		}
	}
}
