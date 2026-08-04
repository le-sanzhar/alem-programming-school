package bootcamp

import (
	"github.com/alem-platform/ap"
)

func PrintBooks(books []*Book) {
	maxNameLen := len("Name")
	maxAuthorLen := len("Author")

	for _, book := range books {
		if len(book.Name) > maxNameLen {
			maxNameLen = len(book.Name)
		}
		if len(book.Author) > maxAuthorLen {
			maxAuthorLen = len(book.Author)
		}
	}
	PrintS("Name")
	PrintBS(maxNameLen - 3)
	PrintS("Author")
	PrintBS(maxAuthorLen - 5)
	PrintS("Year")
	ap.PutRune('\n')

	for _, book := range books {
		PrintS(book.Name)
		PrintBS(maxNameLen - len(book.Name) + 1)
		PrintS(book.Author)
		PrintBS(maxAuthorLen - len(book.Author) + 1)
		y := Itoaa(book.Year)
		PrintS(y)
		ap.PutRune('\n')
	}
}

func PrintS(str string) {
	for _, s := range str {
		ap.PutRune(s)
	}
}

func PrintBS(n int) {
	for i := 0; i < n; i++ {
		ap.PutRune(' ')
	}
}

func Itoaa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n

	}
	result := ""
	for n > 0 {
		dig := n % 10
		result = string('0'+dig) + result
		n /= 10
	}
	return sign + result
}
