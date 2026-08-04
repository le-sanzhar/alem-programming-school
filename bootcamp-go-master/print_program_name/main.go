package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	args := os.Args[0]
	str := ""
	for i := len(args) - 1; i >= 0; i-- {
		if args[i] == '/' {
			break
		}
		str += string(args[i])
	}
	for i := len(str) - 1; i >= 0; i-- {
		ap.PutRune(rune(str[i]))
	}
	ap.PutRune('\n')
}
