package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	for _, args := range os.Args[1:] {
		for _, r := range args {
			ap.PutRune(r)
		}
		ap.PutRune('\n')
	}
}
