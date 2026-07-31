package io

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// InputHandler handles user input for the game grid and validates it
func InputHandler(arr *[][]int) {
	h, w := Input2Num(false)
	cell, empty, validInput := false, false, true
	reader := bufio.NewReader(os.Stdin)

	*arr = make([][]int, h)
	for i := range *arr {
		(*arr)[i] = make([]int, w)
	}

	for i := 0; i < h; i++ {
		fmt.Printf("Enter row %d: ", i+1)
		l, _ := reader.ReadString('\n')
		l = strings.TrimSpace(l)

		if len(l) != w {
			fmt.Println("Invalid row length, please enter expected length.")

		}

		for j, v := range l {
			if v == '#' {
				cell = true
				(*arr)[i][j] = 1
			} else if v == '.' {
				empty = true
				(*arr)[i][j] = 0
			} else {
				fmt.Println("Invalid input: only '#' and '.' characters are allowed.")

			}

			for i := 0; i < h; i++ {
				fmt.Printf("Enter row %d: ", i+1)
				l, _ := reader.ReadString('\n')
				l = strings.TrimSpace(l)

				if len(l) != w {
					fmt.Println("Error: Not equal characters.")
					validInput = false
					os.Exit(0)
				}

				for j, v := range l {
					if v == '#' {
						cell = true
						(*arr)[i][j] = 1
					} else if v == '.' {
						empty = true
						(*arr)[i][j] = 0
					} else {
						fmt.Println("Error: Invalid characters.")
						os.Exit(0)
					}
				}

				if !validInput {
					break
				}
			}

			if !cell {
				fmt.Println("Eror: No cell(#) on the grid.")
				os.Exit(0)

			}
		}

		if !cell {
			fmt.Println("No live cells found.")
			os.Exit(0)
		}

		if !empty {
			fmt.Println("No empty cells found.")
			os.Exit(0)
		}
	}
}

// Input2Num reads input from the user and returns two integers
func Input2Num(IsCordinate bool) (int, int) {
	var a, b int
	reader := bufio.NewReader(os.Stdin)

	for a == 0 || b == 0 {
		if !IsCordinate {
			fmt.Print("Enter the size of the grid: ")
		} else {
			fmt.Print("Enter your coordinates: ")
		}

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		r := strings.Fields(input)

		if len(r) != 2 {

			fmt.Println("Invalid imput: Expected exactly two values.")

			os.Exit(0)

		}

		a1, err1 := strconv.Atoi(r[0])
		b1, err2 := strconv.Atoi(r[1])

		if err1 != nil || err2 != nil || a1 == 0 || b1 == 0 {

			fmt.Println("Invalid imput: Both values must be positive integers.")

		}

		if !IsCordinate && (a1 < 3 || b1 < 3 || a1 > 100 || b1 > 100) {
			fmt.Println("Invalid input: Grid size must be bigger that 2x2")
			os.Exit(0)
		}

		if !IsCordinate && (a1 <= 2 || b1 <= 2 || a1 > 100 || b1 > 100) {
			fmt.Println("Error: Invalid input.")
			os.Exit(0)

		}

		a, b = a1, b1
	}

	if !IsCordinate {
		return a, b
	} else {
		return a - 1, b - 1
	}
}
