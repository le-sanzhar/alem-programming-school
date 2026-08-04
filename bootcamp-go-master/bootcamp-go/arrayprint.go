package bootcamp

import "github.com/alem-platform/ap"

func ArrayPrint(arr [20]int) {
	for i := 0; i < len(arr); i++ {
		ArrayPutNumber(arr[i])
		if i != 19 {
			ap.PutRune(' ')
		}
	}
}

func ArrayPutNumber(n int) {
	if n == 0 {
		ap.PutRune('0')
	}
	if n < 0 {
		ap.PutRune('-')
		n = -n
	}
	ArrayPutNumber2(n)
}

func ArrayPutNumber2(n int) {
	if n < 10 {
		ap.PutRune(rune(n + '0'))
		return
	}
	ArrayPutNumber2(n / 10)
	ap.PutRune(rune(n%10 + '0'))
}
