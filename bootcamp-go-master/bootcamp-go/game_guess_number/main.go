package main

import (
	"fmt"
	"math/rand"

	"github.com/alem-platform/ap"
)

func main() {
	target := rand.Intn(100) + 1

	for {
		PrintMessage("Guess number: ")
		var guess int
		_, err := fmt.Scanf("%d", &guess)
		if err != nil {
			PrintMessage("Invalid input.\n")
			continue
		}
		if guess < target {
			PrintMessage("Higher\n")
		} else if guess > target {
			PrintMessage("Lower\n")
		} else {
			PrintMessage("Match, you win!\n")
			break
		}
	}
}

func PrintMessage(sms string) {
	for _, r := range sms {
		ap.PutRune(r)
	}
}
