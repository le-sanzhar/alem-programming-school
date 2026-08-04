package bootcamp

import (
	"os"

	"github.com/alem-platform/ap"
)

func Interpret(code string, input string) {
	memory := make([]byte, 30000)
	ptr := 0
	codeindex := 0
	loopstack := []int{}

	for codeindex < len(code) {
		switch code[codeindex] {
		case '>':
			ptr++
		case '<':
			ptr--
		case '+':
			memory[ptr]++
		case '-':
			memory[ptr]--
		case '.':
			Print(string(memory[ptr]))
		case ',':
			if len(input) > 0 {
				memory[ptr] = input[0]
				input = input[1:]
			} else {
				memory[ptr] = 0
			}
		case '[':
			if memory[ptr] == 0 {
				loopcount := 1
				for loopcount > 0 {
					codeindex++
					switch code[codeindex] {
					case '[':
						loopcount++
					case ']':
						loopcount--
					}
				}
			} else {
				loopstack = append(loopstack, codeindex)
			}
		case ']':
			if memory[ptr] != 0 {
				codeindex = loopstack[len(loopstack)-1]
			} else {
				loopstack = loopstack[:len(loopstack)-1]
			}
		}

		codeindex++
	}
}

func Print(s string) {
	for _, r := range s {
		ap.PutRune(rune(r))
	}
}

func main() {
	args := os.Args
	if len(args) > 2 {
		Interpret(args[1], args[2])
	} else {
		Interpret(args[1], "")
	}
}
