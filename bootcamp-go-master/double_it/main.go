package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func Recursia(sum int) {
	if sum < 0 {
		ap.PutRune('-')
		sum = -sum
	}
	PutNumber1(sum)
}

func PutNumber1(sum int) {
	if sum < 10 {
		ap.PutRune(rune('0' + sum))
		return
	}
	PutNumber1(sum / 10)
	ap.PutRune(rune('0' + sum%10))
}

func main() {
	var a int
	fmt.Scanf("%d", &a)
	for i := 0; i < a; i++ {
		var b int
		fmt.Scanf("%d", &b)
		b *= 2
		Recursia(b)
		if i < a-1 {
			ap.PutRune(' ')
		}
	}
}
