package bootcamp

import (
	"os"
)

type Book struct {
	Name   string
	Author string
	Year   int
}

func GetBooksFromCsv(path string) []*Book {
	content, _ := os.ReadFile(path)
	str := string(content)
	rows := SplitS(str)

	ind0 := 1
	ind1 := 2
	ind2 := 0
	headers := SplitW(rows[0])
	for i, r := range headers {
		if r == "Name" {
			ind0 = i
		}
		if r == "Author" {
			ind1 = i
		}
		if r == "Year" {
			ind2 = i
		}
	}
	var names []string
	var authors []string
	var years []string

	for i := 1; i < len(rows); i++ {
		words := SplitW(rows[i])
		for j := 0; j < len(rows[i]); j++ {
			if j == ind0 {
				names = append(names, words[j])
			}
			if j == ind1 {
				authors = append(authors, words[j])
			}
			if j == ind2 {
				years = append(years, words[j])
			}
		}
	}
	var books []*Book
	for i := 0; i < len(names); i++ {
		books = append(books, &Book{names[i], authors[i], Atoii(years[i])})
	}
	return books
}

func SplitS(content string) []string {
	s := ""
	var str []string
	for _, r := range content {
		if r == '\n' {
			str = append(str, s)
			s = ""
			continue
		}
		s += string(r)
	}
	str = append(str, s)
	return str
}

func SplitW(content string) []string {
	s := ""
	var str []string
	for _, r := range content {
		if r == ',' {
			str = append(str, s)
			s = ""
			continue
		}
		s += string(r)
	}
	str = append(str, s)
	return str
}

func Atoii(s string) int {
	result := 0
	sign := 1
	i := 0
	if len(s) == 0 {
		return 0
	}
	if s[0] == '-' {
		sign = -1
		i++

	} else if s[0] == '+' {
		i++
	}
	for ; i < len(s); i++ {
		dig := int(s[i] - '0')
		if dig < 0 || dig > 9 {
			return 0
		}
		result = result*10 + dig
	}
	return sign * result
}
