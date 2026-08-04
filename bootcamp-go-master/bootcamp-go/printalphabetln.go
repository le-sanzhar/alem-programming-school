package bootcamp

import "github.com/alem-platform/ap"

func PrintAlphabetLn() {
	for i := 0; i <= 25; i++ {
		ap.PutRune(rune(i) + 97)
	}
	ap.PutRune('\n')
}
