package solutions

import (
	"strings"
)

func Day03PartA(input string, verbose bool) (int, error) {
	rows := strings.Split(input, "\n")

	grid := make([][]int, len(rows))
	for i := range grid {
		grid[i] = make([]int, len(rows[0]))
	}

	for y, row := range rows {
		for x, col := range row {
			if col == '#' {
				grid[y][x] = 1
			}
		}
	}

	total := 0
	for y, row := range grid {
		for x, col := range row {
			if col == 1 {
				total += findSquare(grid, x, y)
			}
		}
	}

	return total, nil
}

func findSquare(grid [][]int, x, y int) int {
	height := len(grid)
	width := len(grid[0])

	total := 0

	// search vertically
	for dy := y + 1; dy < height; dy++ {
		if grid[dy][x] == 1 {
			dist := dy - y

			if x+dist >= width {
				continue
			}

			if grid[dy][x+dist] == 1 &&
				grid[y][x+dist] == 1 {
				total++
			}
		}
	}

	return total
}

func Day03PartB(input string, verbose bool) (int, error) {
	rows := strings.Split(input, "\n")

	grid := make([][]int, len(rows))
	for i := range grid {
		grid[i] = make([]int, len(rows[0]))
	}

	for y, row := range rows {
		for x, col := range row {
			if col == '#' {
				grid[y][x] = 1
			}
		}
	}

	total := 0
	for y, row := range grid {
		for x, col := range row {
			if col == 1 {
				total += findSquare2(grid, x, y)
			}
		}
	}

	return total, nil
}

func findSquare2(grid [][]int, x, y int) int {
	height := len(grid)
	width := len(grid[0])

	total := 0

	for dx := x + 1; dx < width; dx++ {
		for dy := y; dy < height; dy++ {
			if grid[dy][dx] == 1 {
				a, b := dx-x, dy-y

				if x-b < 0 || dy+a >= height {
					continue
				}

				if grid[y+a][x-b] == 1 &&
					grid[dy+a][dx-b] == 1 {
					total++
				}
			}
		}
	}

	return total
}
