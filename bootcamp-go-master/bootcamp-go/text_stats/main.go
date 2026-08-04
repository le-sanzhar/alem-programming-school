package main

import (
	"bufio"
	"os"
	"strings"

	"github.com/alem-platform/ap"
)

func main() {
	var s string

	reader := bufio.NewReader(os.Stdin)
	_ = reader
	_ = s

	Print("Enter text: ")
	s, _ = reader.ReadString('\n')
	CalculateAll(s)
}

func CalculateAll(s string) {
	s = Replace(s, "\n", "")

	PrintLn("Characters: " + Itoa(_Chars(s)))
	PrintLn("Sentences: " + Itoa(_Sentences(s)))
	PrintLn("Words: " + Itoa(_Words(s)))
	PrintLn("Letters: " + Itoa(_Letters(s)))
	PrintLn("Vowels: " + Itoa(_Vowels(s)))
	PrintLn("Consonants: " + Itoa(_Consonants(s)))
	PrintLn("Digits: " + Itoa(_Digits(s)))
	PrintLn("Spaces: " + Itoa(_Spaces(s)))
	PrintLn("Special Characters: " + Itoa(_SpecialCharacters(s)))
}

func Itoa(n int) string {
	var s string = ""
	if n < 0 {
		s = "-"
		n *= -1
	}
	if n < 10 {
		return string(rune(n + 48))
	}
	s = s[:] + Itoa(n / 10)[:]
	return s[:] + string(rune(n%10+48))
}

func PutNumber(n int) {
	digits := []rune("0123456789")
	if n < 0 {
		ap.PutRune('-')
		n *= -1
	}
	if n < 10 {
		ap.PutRune(digits[n])
		return
	}

	PutNumber(n / 10)
	ap.PutRune(digits[n%10])
}

func Print(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
}

func PrintLn(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
	ap.PutRune('\n')
}

func Split(s string, sep string) []string {
	var result []string

	var i int = 0
	for i+len(sep) < len(s) {
		if s[i:i+len(sep)] == sep {
			if len(sep) == 0 {
				result = append(result, s[:i+1])
				s = s[i+1:]
			} else {
				result = append(result, s[:i])
				s = s[i+len(sep):]
			}
			i = 0
			continue
		}
		i++
	}
	if len(s[:]) > 0 {
		result = append(result, s[:])
	}
	if len(result) == 0 {
		result = append(result, "")
	}
	return result
}

func Replace(s string, old string, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			s = s[:i] + new + s[i+len(old):]
			i += len(old)
		}
	}
	return s
}

func ReplaceMany(s, replace_to string, str ...string) string {
	for _, old := range str {
		for i := 0; i+len(old) <= len(s); i++ {
			if s[i:i+len(old)] == old {
				s = s[:i] + replace_to + s[i+len(old):]
				i += len(old)
			}
		}
	}
	return s
}

func ToLower(s string) string {
	var ans string
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		ans = ans[:] + string(c)
	}
	return ans
}

func _Chars(s string) int {
	return len(s)
}

func _Sentences(s string) int {
	s = ToLower(s)
	s = Replace(s, "!", ".")
	var parts []string = Split(Replace(Replace(s, "?", "."), "!", "."), ".")

	var size int = 0

	for _, sentence := range parts {
		var words []string = Split(sentence, " ")
		for _, word := range words {
			if IsWord(word) {
				size++
				break
			}
		}
	}
	return size
}

func _Words(s string) int {
	c := 0
	inWord := false
	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alphanumeric := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	for _, char := range s {
		if strings.ContainsRune(letters, char) {
			if !inWord {
				c++
				inWord = true
			}
		} else if !strings.ContainsRune(alphanumeric, char) {
			inWord = false
		}
	}
	return c
}

func _Letters(s string) int {
	s = ToLower(s)
	var size int = 0

	for _, c := range s {
		if IsLetter(c) {
			size++
		}
	}
	return size
}

func _Vowels(s string) int {
	s = ToLower(s)
	var size int = 0

	for _, c := range s {
		if IsVowel(c) {
			size++
		}
	}
	return size
}

func _Consonants(s string) int {
	s = ToLower(s)
	var size int = 0

	for _, c := range s {
		if IsLetter(c) && !IsVowel(c) {
			size++
		}
	}
	return size
}

func _Digits(s string) int {
	var size int = 0

	for _, c := range s {
		if IsDigit(c) {
			size++
		}
	}
	return size
}

func _Spaces(s string) int {
	var size int = 0

	for _, c := range s {
		if c == ' ' {
			size++
		}
	}
	return size
}

func _SpecialCharacters(s string) int {
	s = ToLower(s)
	var size int = 0

	for _, c := range s {
		if !(IsDigit(c) || IsLetter(c) || c == ' ') {
			size++
		}
	}
	return size
}

func IsWord(word string) bool {
	for _, c := range word {
		if IsLetter(c) {
			return true
		}
	}
	return false
}

func IsLetter(c rune) bool {
	return c >= 'a' && c <= 'z'
}

func IsVowel(c rune) bool {
	vowels := []rune("aeiou")
	for _, v := range vowels {
		if c == v {
			return true
		}
	}
	return false
}

func IsDigit(c rune) bool {
	return c >= '0' && c <= '9'
}
