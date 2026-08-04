package main

import "github.com/alem-platform/ap"

func main() {
	h10 := '0'
	h1 := '0'
	m10 := '0'
	m1 := '0'
	for i := 0; i > -1; i++ {
		for j := 0; j < 10; j++ {
			ap.PutRune(h10)
			ap.PutRune(h1)
			ap.PutRune(':')
			ap.PutRune(m10)
			ap.PutRune(m1)
			m1 += 1
			ap.PutRune('\n')
		}
		m1 = '0'
		m10 += 1
		if m10 > '5' {
			m10 = '0'
			h1 += 1
		}
		if h1 > '9' {
			h10 += 1
			h1 = '0'
		}
		if h10 == '2' && h1 == '4' {
			break
		}
	}
}
