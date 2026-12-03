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

func rotated_squares(grid []string) int {
	height := len(grid)
	width := len(grid[0])

	amount := 0

	for y := 0; y < height-1; y++ {
		for x := 0; x < width-1; x++ {
			if grid[y][x] == '#' {
			outer:
				for y_dist := 0; y_dist < height; y_dist++ {
					for x_dist := 1; x_dist < width; x_dist++ {
						if x_dist == 0 && y_dist == 0 {
							continue
						}

						ypoints := []int{y + y_dist, y + y_dist + x_dist, y + x_dist}
						xpoints := []int{x + x_dist, x + x_dist - y_dist, x - y_dist}

						for i := 0; i < 3; i++ {
							next_x := xpoints[i]
							next_y := ypoints[i]
							if next_x < 0 || next_x >= width || next_y < 0 || next_y >= height {
								continue outer
							}
						}

						if grid[y+y_dist][x+x_dist] == '#' &&
							grid[y+y_dist+x_dist][x+x_dist-y_dist] == '#' &&
							grid[y+x_dist][x-y_dist] == '#' {
							amount++
						}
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
	part2 := rotated_squares(grid)

	fmt.Printf("%d %d\n", part1, part2)
}
