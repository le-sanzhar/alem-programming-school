package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func main() {
	arr := [20]int{}

	var N, min, max int
	fmt.Scanf("%d", &N)

	if N == 0 {
		return
	}

	for i := 0; i < N; i++ {
		fmt.Scanf("%d", &arr[i])
		if i == 0 {
			max = arr[0]
			min = max
		}
		if arr[i] > max {
			max = arr[i]
		}
		if arr[i] < min {
			min = arr[i]
		}
	}

	PutNumber(max)
	ap.PutRune(' ')
	PutNumber(min)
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
