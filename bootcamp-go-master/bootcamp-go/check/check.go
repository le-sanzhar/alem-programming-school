package main

import (
	"bootcamp/list"
	"fmt"
)

func main() {
	l := list.NewList()
	l.PushBack(10)
	l.PushBack(20)
	l.PushBack(30)

	length := l.Len()
	fmt.Println(length)
	// Output:
	// 3
}
