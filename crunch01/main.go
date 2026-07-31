package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func main() {
	// var H int
	// fmt.Scanf("%d", H)
	var W int
	fmt.Scanf("%d", &W)
	// CellH:=3
	// CellW:=7
	// Field:=[301][801] rune{}
	arr := [25]rune{}
	arr[0] = ' '
	arr[W*8] = ' '
	for i := 1; i < W*8-1; i++ {
		arr[i] = '_'
	}
	for i := 0; i < W*8+1; i++ {
		ap.PutRune(arr[i])
	}
}
