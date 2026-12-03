package main

import (
	"fmt"
	"os"
)

func main() {
	// Check number of arguments
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	// Create grid
	var grid [9][9]int

	// Parse input
	for i := 0; i < 9; i++ {
		if len(os.Args[i+1]) != 9 {
			fmt.Println("Error")
			return
		}

		for j := 0; j < 9; j++ {
			char := os.Args[i+1][j]

			if char == '.' {
				grid[i][j] = 0
			} else if char >= '1' && char <= '9' {
				grid[i][j] = int(char - '0')
			} else {
				fmt.Println("Error")
				return
			}
		}
	}

	// Solve sudoku
	if !Solve(&grid) {
		fmt.Println("Error")
		return
	}

	// Print result
	PrintGrid(grid)
}
