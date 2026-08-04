package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	args := len(os.Args) - 1
	Count(args)
}

func Count(num int) {
	if num == 0 {
		ap.PutRune('0')
		ap.PutRune('\n')
	}
	var temp [10]rune
	i := len(temp)
	for num > 0 {
		i--
		temp[i] = rune('0' + num%10)
		num /= 10
	}
	for _, r := range temp[i:] {
		ap.PutRune(rune(r))
	}
	ap.PutRune('\n')
}
