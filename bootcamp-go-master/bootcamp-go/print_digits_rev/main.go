package main

import "github.com/alem-platform/ap"

func main() {
	for i := 0; i <= 9; i++ {
		ap.PutRune(57 - rune(i))
	}
	ap.PutRune('\n')
}
