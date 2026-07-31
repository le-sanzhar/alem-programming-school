package main

import (
	"github.com/alem-platform/ap"
)

func PutNumber(n int) {
	if n < 0 {
		ap.PutRune('-')
		n = n * -1
	}
	if n < 10 {
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == n {
				ap.PutRune(zero)
				// ap.PutRune('\n')
				return
			} else {
				zero++
			}
		}
	}

	temp := n
	inc := 0
	for temp > 0 {
		temp = temp / 10
		inc++
	}
	temp = n
	ten := 10
	for j := 1; j < inc-1; j++ {
		ten = ten * 10
	}

	for i := 0; i < inc; i++ {
		s := temp / ten
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == s {
				ap.PutRune(zero)
				break
			} else {
				zero++
			}
		}
		temp = temp - (s * ten)
		ten = ten / 10
	}
	// ap.PutRune('\n')
}

func main() {
	PutNumber(-2)
}
