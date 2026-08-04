package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func main() {
	var N int

	fmt.Scanf("%d\n", &N)

	var str string
	for i := 0; i < N; i++ {
		var char rune
		n, _ := fmt.Scanf("%c", &char)
		if n == 0 || char == '\n' {
			break
		}
		str += string(char)
	}

	runes := []rune(str)
	ArrayPrint(runes)
}

func ArrayPrint(arr []rune) {
	for i := 0; i < len(arr); i++ {
		if i != 0 {
			ap.PutRune(' ')
		}
		PutNumber(int(arr[i]))
	}
}

func PutNumber(n int) {
	digits := []rune("0123456789")
	if n < 0 {
		ap.PutRune('-')
		n *= -1
	}

	if n < 10 {
		ap.PutRune(digits[n])
		return
	}

	PutNumber(n / 10)
	ap.PutRune(digits[n%10])
}
