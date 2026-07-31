package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

const (
	Red    = "\033[31m"
	White  = "\033[37m"
	Blue   = "\033[34m"
	Yellow = "\033[33m"
	Reset  = "\033[0m"
)

func PutNumber(n int) {
	if n < 0 {
		ap.PutRune('-')
		n = n * -1
	}
	if n < 10 {
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == n {
				ap.PutRune(zero)
				// ap.PutRune('\n')
				return
			} else {
				zero++
			}
		}
	}

	temp := n
	inc := 0
	for temp > 0 {
		temp = temp / 10
		inc++
	}
	temp = n
	ten := 10
	for j := 1; j < inc-1; j++ {
		ten = ten * 10
	}

	for i := 0; i < inc; i++ {
		s := temp / ten
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == s {
				ap.PutRune(zero)
				break
			} else {
				zero++
			}
		}
		temp = temp - (s * ten)
		ten = ten / 10
	}
}

func PrintAlphabet(n int) {
	for i := 0; i < 4; i++ {
		ap.PutRune(' ')
	}

	counter := 0
	for i := 0; i < n*8; i++ {
		if i%8 == 3 {
			ap.PutRune(rune(counter + 65))
			counter++
		} else {
			ap.PutRune(' ')
		}
	}
	ap.PutRune('\n')
}

func PrintRoof(n int) {
	for i := 0; i < 4; i++ {
		ap.PutRune(' ')
	}
	for i := 0; i < n*8-1; i++ {
		ap.PutRune('_')
	}
	ap.PutRune(' ')
	ap.PutRune('\n')
}

func PrintRow(arr []int, n int, id int, characters [3]rune) {
	for i := 0; i < 3; i++ {
		if i == 1 {
			PutNumber(id + 1)
			ap.PutRune(' ')
			ap.PutRune(' ')
		} else {
			ap.PutRune(' ')
			ap.PutRune(' ')
			ap.PutRune(' ')
		}
		for j := 0; j < n; j++ {
			ap.PutRune('|')
			if arr[j] == 1 {
				if i == 2 {
					for k := 0; k < 7; k++ {
						ap.PutRune('_')
					}
				} else {
					for k := 0; k < 7; k++ {
						ap.PutRune(' ')
					}
				}
			} else if arr[j] == 0 {
				for k := 0; k < 7; k++ {
					ColorString(Red, string(characters[0]))
				}
			} else if arr[j] == 2 {
				if i == 1 {
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
					ColorString(Blue, string(characters[1]))
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
				} else if i == 2 {
					for k := 0; k < 7; k++ {
						ap.PutRune('_')
					}
				} else {
					for k := 0; k < 7; k++ {
						ap.PutRune(' ')
					}
				}
			} else if arr[j] == 3 {
				if i == 1 {
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
					ColorString(Yellow, string(characters[2]))
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
				} else if i == 2 {
					for k := 0; k < 7; k++ {
						ap.PutRune('_')
					}
				} else {
					for k := 0; k < 7; k++ {
						ap.PutRune(' ')
					}
				}
			}

		}
		ap.PutRune('|')
		ap.PutRune('\n')
	}
}

func ColorString(color, value string) {
	str := color + value + Reset
	for i := 0; i < len(str); i++ {
		ap.PutRune(rune(str[i]))
	}
}

func main() {
	var h int
	var w int
	fmt.Scanf("%d %d", &h, &w)

	// Create matrix for input values
	var inp_mtx [][]int = make([][]int, h)
	for i := 0; i < h; i++ {
		inp_mtx[i] = make([]int, w)
	}

	// Get input data and put into input matrix
	var from_char_to_int rune
	for i := 0; i < h; i++ {
		for j := 0; j < w; j++ {
			fmt.Scanf("%c", &from_char_to_int)
			inp_mtx[i][j] = int(from_char_to_int) - 48
		}
		fmt.Scanf("%c", &from_char_to_int)
	}
	characters := [3]rune{}
	for i := 0; i < 3; i++ {
		fmt.Scanf("%c", &characters[i])
	}
	PrintAlphabet(w)
	PrintRoof(w)
	for i := 0; i < h; i++ {
		PrintRow(inp_mtx[i], w, i, characters)
	}
}
