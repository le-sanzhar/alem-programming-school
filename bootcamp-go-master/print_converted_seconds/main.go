package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func Atoi(s string) int {
	var num int64
	var sign int64 = 1
	var start int = 0

	if len(s) == 0 {
		return 0
	}

	if s[0] == '-' {
		sign = -1
		start = 1
	} else if s[0] == '+' {
		start = 1
	}

	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		num = num*10 + int64(s[i]-'0')
	}

	result := sign * num

	if result < -2147483648 || result > 2147483647 {
		return 0
	}

	return int(result)
}

func main() {
	if len(os.Args) != 2 {
		ap.PutRune('N')
		ap.PutRune('V')
		ap.PutRune('\n')
		return
	}

	input := Atoi(os.Args[1])

	if input == 0 {
		ap.PutRune('N')
		ap.PutRune('V')
		ap.PutRune('\n')
		return
	}

	if input < 0 {
		ap.PutRune('N')
		ap.PutRune('V')
		ap.PutRune('\n')
		return
	}

	days := input / 86400
	input %= 86400
	hours := input / 3600
	input %= 3600
	minutes := input / 60
	seconds := input % 60

	if days > 0 {
		RecursiveConv(days)
		ap.PutRune('d')
		ap.PutRune(' ')
	}
	if hours > 0 {
		RecursiveConv(hours)
		ap.PutRune('h')
		ap.PutRune(' ')
	}
	if minutes > 0 {
		RecursiveConv(minutes)
		ap.PutRune('m')
		ap.PutRune(' ')
	}
	if seconds > 0 || (days == 0 && hours == 0 && minutes == 0) {
		RecursiveConv(seconds)
		ap.PutRune('s')
	}
	ap.PutRune('\n')
}

func RecursiveConv(n int) {
	if n < 0 {
		ap.PutRune('-')
		n = -n
	}
	if n < 10 {
		ap.PutRune(rune(n + '0'))
		return
	}
	RecursiveConv(n / 10)
	ap.PutRune(rune(n%10 + '0'))
}
