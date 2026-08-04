package bootcamp

import (
	"bootcamp/firststruct"

	"github.com/alem-platform/ap"
)

func PrintUserInfo(u firststruct.User) {
	PrintString("Name: ")
	PrintString(u.Name)
	ap.PutRune('\n')
	yn := ""
	if u.PasswordReliability() == "undefined" {
		yn = "no"
	} else {
		yn = "yes"
	}
	PrintString("HasPassword: ")
	PrintString(yn)
	ap.PutRune('\n')
}

func PrintString(s string) {
	for _, r := range s {
		ap.PutRune(r)
	}
}
