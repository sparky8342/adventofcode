package day9

import (
	"fmt"
	"loader"
)

type Trace struct {
	b     byte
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

func get_trace(b byte) Trace {
	t := Trace{b: b}
	switch t.b {
	case '|':
		t.up = true
		t.down = true
	case '-':
		t.left = true
		t.right = true
	case 'F':
		t.down = true
		t.right = true
	case '7':
		t.down = true
		t.left = true
	case 'L':
		t.up = true
		t.right = true
	case 'J':
		t.up = true
		t.left = true
	}
	return t
}

func parse_data(data []string) [][]Trace {
	height = len(data)
	width = len(data[0])

	grid := make([][]Trace, height)
	for y := range grid {
		grid[y] = make([]Trace, width)
		for x := 0; x < width; x++ {
			grid[y][x] = get_trace(data[y][x])
		}
	}

	return grid
}

func grid_time(grid [][]Trace) int {
	time := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var base_time int

			switch grid[y][x].b {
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

func fix_board(grid [][]Trace) [][]Trace {
	done := false

	for !done {
		done = true

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if grid[y][x].b != '.' {
					continue
				}

				available := Trace{}
				connected := Trace{}

				if y > 0 && grid[y-1][x].b != '#' {
					if grid[y-1][x].down {
						connected.up = true
						available.up = true
					} else if grid[y-1][x].b == '.' {
						available.up = true
					}
				}

				if x < width-1 && grid[y][x+1].b != '#' {
					if grid[y][x+1].left {
						connected.right = true
						available.right = true
					} else if grid[y][x+1].b == '.' {
						available.right = true
					}
				}

				if y < height-1 && grid[y+1][x].b != '#' {
					if grid[y+1][x].up {
						connected.down = true
						available.down = true
					} else if grid[y+1][x].b == '.' {
						available.down = true
					}
				}

				if x > 0 && grid[y][x-1].b != '#' {
					if grid[y][x-1].right {
						connected.left = true
						available.left = true
					} else if grid[y][x-1].b == '.' {
						available.left = true
					}

				}

				if connected.up && connected.right {
					grid[y][x] = get_trace('L')
				} else if connected.up && connected.down {
					grid[y][x] = get_trace('|')
				} else if connected.up && connected.left {
					grid[y][x] = get_trace('J')
				} else if connected.right && connected.down {
					grid[y][x] = get_trace('F')
				} else if connected.left && connected.right {
					grid[y][x] = get_trace('-')
				} else if connected.left && connected.down {
					grid[y][x] = get_trace('7')
				} else if available.up && available.right && !available.left && !available.down {
					grid[y][x] = get_trace('L')
				} else if available.up && available.down && !available.left && !available.right {
					grid[y][x] = get_trace('|')
				} else if available.up && available.left && !available.down && !available.right {
					grid[y][x] = get_trace('J')
				} else if available.right && available.down && !available.left && !available.up {
					grid[y][x] = get_trace('F')
				} else if available.left && available.right && !available.down && !available.up {
					grid[y][x] = get_trace('-')
				} else if available.left && available.down && !available.right && !available.up {
					grid[y][x] = get_trace('7')
				}

				if grid[y][x].b != '.' {
					done = false
				}
			}
		}
	}

	return grid
}

func fill_board(grid [][]Trace) [][]Trace {
	blocks = 0
	dots := []Pos{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x].b == '#' {
				blocks++
			} else if grid[y][x].b == '.' {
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
			grid[dots[i].y][dots[i].x] = get_trace(traces[dots[i].trace_id])
			if valid(grid, dots[i].x, dots[i].y) && one_loop(grid, dots[i].x, dots[i].y) {
				ok = true
				break
			}
		}
		if ok {
			i++
		} else {
			grid[dots[i].y][dots[i].x] = get_trace('.')
			dots[i].trace_id = -1
			i--
		}
	}

	return grid
}

func one_loop(grid [][]Trace, x int, y int) bool {
	path := 1

	start_x, start_y := x, y

	start := grid[y][x]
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
		trace := grid[y][x]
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

func valid(grid [][]Trace, x int, y int) bool {
	trace := grid[y][x]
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

	if x > 0 && grid[y][x-1].b != '.' {
		left_trace := grid[y][x-1]
		if trace.left && !left_trace.right {
			return false
		}
		if !trace.left && left_trace.right {
			return false
		}
	}
	if x < width-1 && grid[y][x+1].b != '.' {
		right_trace := grid[y][x+1]
		if trace.right && !right_trace.left {
			return false
		}
		if !trace.right && right_trace.left {
			return false
		}
	}
	if y > 0 && grid[y-1][x].b != '.' {
		up_trace := grid[y-1][x]
		if trace.up && !up_trace.down {
			return false
		}
		if !trace.up && up_trace.down {
			return false
		}
	}
	if y < height-1 && grid[y+1][x].b != '.' {
		down_trace := grid[y+1][x]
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
	grid := parse_data(data)

	grid = fix_board(grid)
	part1 := grid_time(grid)

	grid = fill_board(grid)
	part2 := grid_time(grid)

	fmt.Printf("%d %d\n", part1, part2)
}
