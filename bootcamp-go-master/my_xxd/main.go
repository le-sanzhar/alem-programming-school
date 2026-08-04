package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	cols := 16

	if len(os.Args) > 2 && os.Args[1] == "-c" {
		var err error
		cols, err = parseCols(os.Args[2])
		if err != nil {
			return
		}
	}

	if len(os.Args) != 2 && !(len(os.Args) == 4 && os.Args[1] == "-c") {
		printString("usage: my_xxd [-c number] file\n")
		return
	}

	filename := os.Args[len(os.Args)-1]

	data, err := os.ReadFile(filename)
	if err != nil {
		printString("my_xxd: " + filename + ": No such file or directory\n")
		return
	}

	offset := 0
	for offset < len(data) {
		end := offset + cols
		if end > len(data) {
			end = len(data)
		}
		printHexDump(offset, data[offset:end], cols)
		offset += cols
	}
}

func parseCols(input string) (int, error) {
	cols := 0
	var err error
	for _, ch := range input {
		if ch < '0' || ch > '9' {
			return 0, err
		}
		cols = cols*10 + int(ch-'0')
	}
	return cols, nil
}

func printHexDump(offset int, data []byte, cols int) {
	printString(formatOffset(offset))
	printString(": ")
	printString(formatHex(data))
	printString("  ")
	printString(printable(data, cols))
	printString("\n")
}

func formatOffset(offset int) string {
	hexChars := "0123456789abcdef"
	result := ""
	for i := 7; i >= 0; i-- {
		result += string(hexChars[(offset>>(i*4))&0x0f])
	}
	return result
}

func formatHex(data []byte) string {
	result := ""
	for i, b := range data {
		if i > 0 && i%2 == 0 {
			result += " "
		}
		result += byteToHex(b)
	}
	return result
}

func byteToHex(b byte) string {
	hexChars := "0123456789abcdef"
	return string(hexChars[b>>4]) + string(hexChars[b&0x0f])
}

func printable(data []byte, cols int) string {
	result := ""
	for _, b := range data {
		if b >= 32 && b <= 126 {
			result += string(b)
		} else {
			result += "."
		}
	}
	n := (cols-(len(data)%cols))*2 + (cols-(len(data)%cols))/2

	if len(data) < cols {
		for i := 0; i < n; i++ {
			result = " " + result
		}
		if cols == 5 || cols == 9 || cols == 11 {
			result = " " + result
		}
	}

	return result
}

func printString(s string) {
	for _, r := range s {
		ap.PutRune(r)
	}
}
