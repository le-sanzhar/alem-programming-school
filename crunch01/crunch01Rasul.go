package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func PrintRow(arr []int, n int, characters [3]rune) {
	Reset := "\033[0m"
	Red := "\033[31m"
	// var Green = "\033[32m"
	Yellow := "\033[33m"
	Blue := "\033[34m"
	// var Magenta = "\033[35m"
	// var Cyan = "\033[36m"
	// var Gray = "\033[37m"
	White := "\033[97m"
	for i := 0; i < 3; i++ {
		for j := 0; j < n; j++ {
			ap.PutRune('|')
			if arr[j] == 1 {
				if i == 2 {
					for k := 0; k < 7; k++ {
						ap.PutRune('_')
					}
				} else {
					fmt.Print(White)
					for k := 0; k < 7; k++ {
						ap.PutRune('-')
					}
					fmt.Print(Reset)
				}
			} else if arr[j] == 0 {
				fmt.Print(Red)
				for k := 0; k < 7; k++ {
					ap.PutRune(characters[0])
				}
				fmt.Print(Reset)
			} else if arr[j] == 2 {
				if i == 1 {
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
					fmt.Print(Blue)
					ap.PutRune(characters[1])
					fmt.Print(Reset)
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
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
					fmt.Print(Yellow)
					ap.PutRune(characters[2])
					fmt.Print(Reset)
					ap.PutRune(' ')
					ap.PutRune(' ')
					ap.PutRune(' ')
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

func main() {
	var h int
	var w int
	fmt.Scanf("%d %d", &h, &w)

	// Create matrix for input values
	var inp_mtx [][]int = make([][]int, h)
	for i := 0; i < h; i++ {
		inp_mtx[i] = make([]int, w)
	}

	fmt.Println("Get input data and put into input matrix")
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
	for i := 0; i < h; i++ {
		PrintRow(inp_mtx[i], w, characters)
	}
}
