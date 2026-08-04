package bootcamp

import "github.com/alem-platform/ap"

func PutDigit(n int) {
	if n >= 0 && n < 10 {
		switch n {
		case 0:
			ap.PutRune('0')
		case 1:
			ap.PutRune('1')
		case 2:
			ap.PutRune('2')
		case 3:
			ap.PutRune('3')
		case 4:
			ap.PutRune('4')
		case 5:
			ap.PutRune('5')
		case 6:
			ap.PutRune('6')
		case 7:
			ap.PutRune('7')
		case 8:
			ap.PutRune('8')
		case 9:
			ap.PutRune('9')
		}
	}
}
