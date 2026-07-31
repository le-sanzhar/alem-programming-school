package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Read input text from stdin
func ReadText() []string {
	scanner := bufio.NewScanner(os.Stdin)
	var stdin []string

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		words := strings.Fields(line)
		stdin = append(stdin, words...)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println(os.Stderr, "Error while reading input text")
		os.Exit(1)
	}
	return stdin
}

func CheckStdin() bool {
	FileInfo, err := os.Stdin.Stat()
	if err != nil {
		fmt.Println(os.Stderr, "Error accessing stdin")
		return false
	}

	if FileInfo.Mode()&os.ModeCharDevice != 0 { // Check if input is from a terminal
		return false
	}
	return true
}
