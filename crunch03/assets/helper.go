package assets

func CountCells(arr [][]int) int {
	counter := 0
	for _, r := range arr {
		for _, s := range r {
			if s == 1 {
				counter++
			}
		}
	}
	return counter
}
