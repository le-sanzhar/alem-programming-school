package bootcamp

import "github.com/alem-platform/ap"

func PrintBits(n byte) {
	for i := 7; i >= 0; i-- {
		bits := (n >> i) & 1
		ap.PutRune(rune('0' + bits))

	}
	ap.PutRune('\n')
}
