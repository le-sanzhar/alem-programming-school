package main

import (
	"crunch03/assets"
	"crunch03/game_logic"
	"crunch03/io"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	grid    [][]int
	verbose = false
	tick    = 0
	delay   = 2500
)

func main() {
	args := os.Args[1:]

	// Handling flags
	if len(args) != 0 {
		if args[0] == "--help" {
			fmt.Println(`Usage: go run main.go [options]

Options:
--help        : Show the help message and exit
--verbose     : Display detailed information about the simulation, including grid size, number of ticks, speed, and map name
--delay-ms=X: Set the animation speed in milliseconds. Default is 2500 milliseconds`)
			return
		} else if args[0] == "--verbose" {
			verbose = true
		} else if strings.HasPrefix(args[0], "--delay-mx=") {
			// Split the argument at the '=' sign
			parts := strings.SplitN(args[0], "=", 2)
			if len(parts) == 2 {
				// Convert the value after '=' to an integer
				var err error
				delay, err = strconv.Atoi(parts[1])
				if err != nil {
					fmt.Println("Invalid delay value:", parts[1])
					return
				}
			}
		} else {
			fmt.Println("Error: Invalid flag.")
			return
		}
	}

	// Starting Game of Life
	io.InputHandler(&grid)

	for {
		tick++
		if verbose {
			fmt.Printf("Tick: %d\n", tick)
			fmt.Printf("Grid size: %dx%d\n", len(grid), len(grid[0]))
			fmt.Printf("Living cells: %d\n", assets.CountCells(grid))
		}
		io.OutputHandler(grid, len(grid), len(grid[0]))
		time.Sleep(time.Duration(delay) * time.Millisecond)
		game_logic.NextGeneration(&grid, len(grid), len(grid[0]))

		if assets.CountCells(grid) == 0 { // Ends the game if there are no more living cells
			io.OutputHandler(grid, len(grid), len(grid[0]))
			fmt.Println("No living cells left. Simulation ended.")
			break
		}
	}
}
