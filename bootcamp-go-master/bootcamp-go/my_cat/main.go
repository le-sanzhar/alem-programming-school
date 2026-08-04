package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	filename := os.Args[1:]
	if len(filename) == 0 {
		for _, r := range "my_cat file ..." {
			ap.PutRune(r)
		}
		return
	}
	for _, r := range filename {
		content, err := os.ReadFile(r)
		if err != nil {
			st := "my_cat: " + r + ": No such file or directory\n"
			for _, s := range st {
				ap.PutRune(s)
			}
			return
		} else {
			for _, j := range content {
				ap.PutRune(rune(j))
			}
		}
	}
}
