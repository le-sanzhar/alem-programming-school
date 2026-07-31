package game_logic

func NextGeneration(grid *[][]int, M, N int) {
	// Create a new grid to store the future state
	future := make([][]int, M)
	for i := range future {
		future[i] = make([]int, N)
	}

	// Loop through every cell
	for l := 0; l < M; l++ {
		for m := 0; m < N; m++ {
			// Finding number of neighbors that are alive
			aliveNeighbours := 0
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					if (l+i >= 0 && l+i < M) && (m+j >= 0 && m+j < N) {
						aliveNeighbours += (*grid)[l+i][m+j]
					}
				}
			}

			// The cell needs to be subtracted from
			// its neighbors as it was counted before
			aliveNeighbours -= (*grid)[l][m]

			// Implementing the Rules of Life
			// Cell is lonely and dies
			if (*grid)[l][m] == 1 && aliveNeighbours < 2 {
				future[l][m] = 0
			} else if (*grid)[l][m] == 1 && aliveNeighbours > 3 { // Cell dies due to overpopulation
				future[l][m] = 0
			} else if (*grid)[l][m] == 0 && aliveNeighbours == 3 { // A new cell is born
				future[l][m] = 1
			} else { // Remains the same
				future[l][m] = (*grid)[l][m]
			}
		}
	}

	*grid = future
}
