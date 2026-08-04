package main

import "fmt"

func main() {
	var a, b int
	var div interface{}
	fmt.Scanf("%d", &a)
	fmt.Scanf("%d", &b)
	sum := a + b
	sub := a - b
	mul := a * b
	if b == 0 {
		div = "F"
	} else {
		div = a / b
	}
	fmt.Printf("%d %d %d %v", sum, sub, mul, div)
}
