package day3

import (
	"fmt"
	"loader"
)

func min(a, b int) int {
	if a < b {
		return a
	} else {
		return b
	}
}

func squares(grid []string) int {
	height := len(grid)
	width := len(grid[0])

	amount := 0

	for y := 0; y < height-1; y++ {
		for x := 0; x < width-1; x++ {
			if grid[y][x] == '#' {
				max_dist := min(width-x, height-y)
				for dist := 1; dist < max_dist; dist++ {
					if grid[y+dist][x] == '#' &&
						grid[y][x+dist] == '#' &&
						grid[y+dist][x+dist] == '#' {
						amount++
					}
				}
			}
		}
	}

	return amount
}

func Run() {
	loader.Day = 3
	grid := loader.GetStrings()
	part1 := squares(grid)

	fmt.Printf("%d %d\n", part1, -1)
}
