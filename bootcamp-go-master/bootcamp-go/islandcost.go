package bootcamp

func IslandCost(matrix [][]int, x, y int) int {
	if x < 0 || x >= len(matrix[0]) || y < 0 || y >= len(matrix) || matrix[y][x] == 0 {
		return 0
	}

	cost := 0

	var queue [][]int
	queue = append(queue, []int{x, y})

	directions := [][]int{
		{0, 1},
		{0, -1},
		{1, 0},
		{-1, 0},
	}

	for len(queue) > 0 {
		tx, ty := queue[0][0], queue[0][1]
		if len(queue) == 1 {
			queue = queue[:0]
		} else {
			queue = queue[1:]
		}
		cost += matrix[ty][tx]
		matrix[ty][tx] = 0
		for _, direction := range directions {
			nx := tx + direction[0]
			ny := ty + direction[1]

			if nx >= 0 && nx < len(matrix[0]) && ny >= 0 && ny < len(matrix) {
				if matrix[ny][nx] == 0 {
					continue
				}
				queue = append(queue, []int{nx, ny})
			}
		}
	}

	return cost
}
