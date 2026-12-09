package day9

import (
	"fmt"
	"loader"
)

func fix_board(data []string) int {
	height := len(data)
	width := len(data[0])

	grid := make([][]byte, height)
	for i, line := range data {
		grid[i] = []byte(line)
	}

	done := false

	for !done {
		done = true

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if grid[y][x] != '.' {
					continue
				}

				available := [4]bool{}
				available_count := 0

				connected := [4]bool{}
				connected_count := 0

				if y > 0 && grid[y-1][x] != '#' {
					if grid[y-1][x] == '7' || grid[y-1][x] == '|' || grid[y-1][x] == 'F' {
						connected[0] = true
						connected_count++
						available[0] = true
						available_count++
					} else if grid[y-1][x] == '.' {
						available[0] = true
						available_count++
					}
				}

				if x < width-1 && grid[y][x+1] != '#' {
					if grid[y][x+1] == 'J' || grid[y][x+1] == '-' || grid[y][x+1] == '7' {
						connected[1] = true
						connected_count++
						available[1] = true
						available_count++
					} else if grid[y][x+1] == '.' {
						available[1] = true
						available_count++
					}
				}

				if y < height-1 && grid[y+1][x] != '#' {
					if grid[y+1][x] == 'J' || grid[y+1][x] == '|' || grid[y+1][x] == 'L' {
						connected[2] = true
						connected_count++
						available[2] = true
						available_count++
					} else if grid[y+1][x] == '.' {
						available[2] = true
						available_count++
					}
				}

				if x > 0 && grid[y][x-1] != '#' {
					if grid[y][x-1] == 'L' || grid[y][x-1] == '-' || grid[y][x-1] == 'F' {
						connected[3] = true
						connected_count++
						available[3] = true
						available_count++
					} else if grid[y][x-1] == '.' {
						available[3] = true
						available_count++
					}

				}

				if connected_count == 2 {
					if connected[0] && connected[1] {
						grid[y][x] = 'L'
					} else if connected[0] && connected[2] {
						grid[y][x] = '|'
					} else if connected[0] && connected[3] {
						grid[y][x] = 'J'
					} else if connected[1] && connected[2] {
						grid[y][x] = 'F'
					} else if connected[1] && connected[3] {
						grid[y][x] = '-'
					} else if connected[2] && connected[3] {
						grid[y][x] = '7'
					}
					done = false
				} else if available_count == 2 {
					if available[0] && available[1] {
						grid[y][x] = 'L'
					} else if available[0] && available[2] {
						grid[y][x] = '|'
					} else if available[0] && available[3] {
						grid[y][x] = 'J'
					} else if available[1] && available[2] {
						grid[y][x] = 'F'
					} else if available[1] && available[3] {
						grid[y][x] = '-'
					} else if available[2] && available[3] {
						grid[y][x] = '7'
					}
					done = false
				}

			}
		}
	}

	time := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var base_time int

			switch grid[y][x] {
			case '#':
				continue
			case '.':
				continue
			case '|':
				base_time = 2
			case '-':
				base_time = 3
			case 'F':
				base_time = 5
			case '7':
				base_time = 7
			case 'L':
				base_time = 11
			case 'J':
				base_time = 13
			}

			time += base_time * (1 + y + x*1000)
		}
	}

	return time
}

func Run() {
	loader.Day = 9
	data := loader.GetStrings()

	part1 := fix_board(data)

	fmt.Printf("%d %d\n", part1, -1)
}
