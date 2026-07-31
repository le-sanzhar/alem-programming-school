package io

import "fmt"

func OutputHandler(arr [][]int, M, N int) {
	for i := 0; i < M; i++ {
		for j := 0; j < N; j++ {
			if arr[i][j] == 0 {
				fmt.Print(".")
			} else {
				fmt.Print("x")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
