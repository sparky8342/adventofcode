package day9

import (
	"fmt"
	"loader"
)

type Trace struct {
	up    bool
	right bool
	down  bool
	left  bool
}

type Pos struct {
	x        int
	y        int
	trace_id int
}

var height, width int
var blocks int

func grid_time(grid [][]byte) int {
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

func fix_board(data []string) [][]byte {
	height = len(data)
	width = len(data[0])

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

	return grid
}

func fill_board(grid [][]byte) [][]byte {
	blocks = 0
	dots := []Pos{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] == '#' {
				blocks++
			} else if grid[y][x] == '.' {
				dots = append(dots, Pos{x: x, y: y, trace_id: -1})
			}
		}
	}

	traces := []byte("|-F7LJ")

	i := 0
	for i < len(dots) {
		ok := false
		for dots[i].trace_id < len(traces)-1 {
			dots[i].trace_id++
			grid[dots[i].y][dots[i].x] = traces[dots[i].trace_id]
			if valid(grid, dots[i].x, dots[i].y) && one_loop(grid, dots[i].x, dots[i].y) {
				ok = true
				break
			}
		}
		if ok {
			i++
		} else {
			grid[dots[i].y][dots[i].x] = '.'
			dots[i].trace_id = -1
			i--
		}
	}

	return grid
}

func trace_connects(b byte) Trace {
	switch b {
	case '|':
		return Trace{up: true, down: true}
	case '-':
		return Trace{left: true, right: true}
	case 'F':
		return Trace{down: true, right: true}
	case '7':
		return Trace{down: true, left: true}
	case 'L':
		return Trace{up: true, right: true}
	case 'J':
		return Trace{up: true, left: true}
	case '#':
		return Trace{}
	default:
		return Trace{}
	}
}

func one_loop(grid [][]byte, x int, y int) bool {
	path := 1

	start_x, start_y := x, y

	start := trace_connects(grid[y][x])
	dir := Trace{}
	if start.left {
		dir.left = true
		x--
	} else if start.right {
		dir.right = true
		x++
	} else if start.up {
		dir.up = true
		y--
	} else if start.down {
		dir.down = true
		y++
	}

	for !(x == start_x && y == start_y) {
		trace := trace_connects(grid[y][x])
		if trace.left && !dir.right {
			x--
			dir = Trace{left: true}
		} else if trace.right && !dir.left {
			x++
			dir = Trace{right: true}
		} else if trace.up && !dir.down {
			y--
			dir = Trace{up: true}
		} else if trace.down && !dir.up {
			y++
			dir = Trace{down: true}
		} else {
			return true // incomplete loop
		}
		path++
	}

	return path == width*height-blocks
}

func valid(grid [][]byte, x int, y int) bool {
	trace := trace_connects(grid[y][x])
	if x == 0 && trace.left {
		return false
	}
	if x == width-1 && trace.right {
		return false
	}

	if y == 0 && trace.up {
		return false
	}
	if y == height-1 && trace.down {
		return false
	}

	if x > 0 && grid[y][x-1] != '.' {
		left_trace := trace_connects(grid[y][x-1])
		if trace.left && !left_trace.right {
			return false
		}
		if !trace.left && left_trace.right {
			return false
		}
	}
	if x < width-1 && grid[y][x+1] != '.' {
		right_trace := trace_connects(grid[y][x+1])
		if trace.right && !right_trace.left {
			return false
		}
		if !trace.right && right_trace.left {
			return false
		}
	}
	if y > 0 && grid[y-1][x] != '.' {
		up_trace := trace_connects(grid[y-1][x])
		if trace.up && !up_trace.down {
			return false
		}
		if !trace.up && up_trace.down {
			return false
		}
	}
	if y < height-1 && grid[y+1][x] != '.' {
		down_trace := trace_connects(grid[y+1][x])
		if trace.down && !down_trace.up {
			return false
		}
		if !trace.down && down_trace.up {
			return false
		}
	}

	return true
}

func Run() {
	loader.Day = 9
	data := loader.GetStrings()

	grid := fix_board(data)
	part1 := grid_time(grid)

	grid = fill_board(grid)
	part2 := grid_time(grid)

	fmt.Printf("%d %d\n", part1, part2)
}
