package main

import "github.com/alem-platform/ap"

func main() {
	for i := 0; i <= 25; i++ {
		ap.PutRune(rune(i) + 97)
		ap.PutRune(rune(i) + 65)
	}
	ap.PutRune('\n')
}
