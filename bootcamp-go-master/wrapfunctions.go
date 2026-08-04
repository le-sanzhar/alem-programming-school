package bootcamp

import (
	"github.com/alem-platform/ap"
)

func WrapperPrintStr(fn func(str *string)) func(str *string) {
	return func(str *string) {
		for _, char := range *str {
			ap.PutRune(char)
		}
		ap.PutRune('\n')
		fn(str)
	}
}

func WrapperRot1(fn func(str *string)) func(str *string) {
	return func(str *string) {
		runes := []rune(*str)
		for i := range runes {
			if runes[i] >= 'a' && runes[i] <= 'z' {
				runes[i] = 'a' + ((runes[i] - 'a' + 1) % 26)
			} else if runes[i] >= 'A' && runes[i] <= 'Z' {
				runes[i] = 'A' + ((runes[i] - 'A' + 1) % 26)
			}
		}
		*str = string(runes)
		fn(str)
	}
}

func WrapperRot13(fn func(str *string)) func(str *string) {
	return func(str *string) {
		runes := []rune(*str)
		for i := range runes {
			switch {
			case runes[i] >= 'a' && runes[i] <= 'z':
				runes[i] = 'a' + (runes[i]-'a'+13)%26
			case runes[i] >= 'A' && runes[i] <= 'Z':
				runes[i] = 'A' + (runes[i]-'A'+13)%26
			}
		}
		*str = string(runes)
		fn(str)
	}
}

func WrapperReverseStr(fn func(str *string)) func(str *string) {
	return func(str *string) {
		runes := []rune(*str)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		*str = string(runes)
		fn(str)
	}
}

func WrapFunctions(decs []func(func(*string)) func(*string)) func(*string) {
	return func(str *string) {
		for _, r := range decs {
			fn := r(func(s *string) {})
			fn(str)
		}
	}
}
