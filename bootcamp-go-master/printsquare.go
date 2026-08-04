package bootcamp

import "github.com/alem-platform/ap"

func PrintSquare(w int) {
	for i := 0; i < w; i++ {
		ap.PutRune('0')
		for j := 1; j < w; j++ {
			ap.PutRune(' ')
			ap.PutRune('0')
		}
		ap.PutRune('\n')
	}
}
