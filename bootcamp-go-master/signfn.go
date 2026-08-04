package bootcamp

import "github.com/alem-platform/ap"

func Sign(n int) {
	if n == 0 {
		ap.PutRune('0')
	} else if n < 0 {
		ap.PutRune('-')
	} else {
		ap.PutRune('+')
	}
}
