package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

// Helper to get a square from the grid, return "" if outside range
func safeGet(arr [][]string, x, y int) string {
	if x >= len(arr[0]) {
		return ""
	}

	if y >= len(arr) {
		return ""
	}

	return arr[y][x]
}

func main() {
	// Get lines
	lines := strings.Split(input, "\n")
	grid := make([][]string, 0)
	// Make the lines into a 2D array
	for _, line := range lines {
		grid = append(grid, strings.Split(line, ""))
	}

	lineCount := len(grid)
	colCount := len(grid[0])

	squares := 0

	// Iterate over every square
	for x := 0; x <= colCount; x++ {
		for y := 0; y <= lineCount; y++ {
			// Iterate over all side lengths of candidate squares
			for sidelength := 1; sidelength <= lineCount; sidelength++ {

				// Define the 4 corners
				tl := safeGet(grid, x, y)
				tr := safeGet(grid, x+sidelength, y)
				br := safeGet(grid, x+sidelength, y+sidelength)
				bl := safeGet(grid, x, y+sidelength)

				// If all trees, increment the square counter
				if tl == "#" && tr == "#" && br == "#" && bl == "#" {
					squares++
				}

			}
		}
	}

	fmt.Println("Squares:", squares)
	squares = 0

	for x := 0; x <= colCount; x++ {
		for y := 0; y <= lineCount; y++ {
			for sidelength := 1; sidelength <= lineCount; sidelength++ {
				// For part 2, also skew each side (mimic rotation)
				for skew := 0; skew < sidelength; skew++ {
					tl := safeGet(grid, x+skew, y)
					tr := safeGet(grid, x+sidelength, y+skew)
					br := safeGet(grid, x+sidelength-skew, y+sidelength)
					bl := safeGet(grid, x, y+sidelength-skew)

					if tl == "#" && tr == "#" && br == "#" && bl == "#" {
						squares++
					}
				}
			}
		}
	}

	fmt.Println("Rotated squares:", squares)
}
