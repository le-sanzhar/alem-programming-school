package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	lines := 0
	words := 0
	args := os.Args[1:]
	if len(args) == 0 {
		for _, r := range "my_wc [-lwc] file" {
			ap.PutRune(r)
		}
		return
	}
	lwc := ""
	for _, r := range args {
		if r == "-l" || r == "-w" || r == "-c" {
			lwc = r
			continue
		}
		content, _ := os.ReadFile(r)
		if content == nil {
			str := "my_wc: " + r + ": No such file or directory\n"
			for _, r := range str {
				ap.PutRune(r)
			}
			return
		}

		for _, r := range content {
			if r == '\n' {
				lines++
			}
		}

		newstr := ""
		for i := 0; i < len(content); i++ {
			if content[i] == ' ' || content[i] == '.' || content[i] == '\n' {
				if newstr != "" {
					words++
					newstr = ""
				}
			} else {
				newstr += string(content[i])
			}
		}
		if newstr != "" {
			words++
		}

		if lwc == "" {
			PrintInt(lines)
			ap.PutRune(' ')
			PrintInt(words)
			ap.PutRune(' ')
			PrintInt(len(content))
			ap.PutRune(' ')
			PrintFile(r)
		}
		if lwc == "-l" {
			PrintInt(lines)
			ap.PutRune(' ')
			PrintFile(r)
		}
		if lwc == "-w" {
			PrintInt(words)
			ap.PutRune(' ')
			PrintFile(r)
		}
		if lwc == "-c" {
			PrintInt(len(content))
			ap.PutRune(' ')
			PrintFile(r)
		}
	}
}

func PrintInt(n int) {
	if n < 0 {
		n = -n
		ap.PutRune('-')
	}
	if n/10 == 0 {
		ap.PutRune(rune('0' + n))
		return
	}
	PrintInt(n / 10)
	ap.PutRune(rune('0' + n%10))
}

func PrintFile(filename string) {
	for _, r := range filename {
		ap.PutRune(r)
	}
	ap.PutRune('\n')
}
