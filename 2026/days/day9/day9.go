package day9

import (
	"fmt"
	"loader"
)

type Trace struct {
	b           byte
	connections int
}

type Pos struct {
	x        int
	y        int
	trace_id int
}

const (
	UP    = 1
	RIGHT = 1 << 1
	DOWN  = 1 << 2
	LEFT  = 1 << 3

	BAR   = UP | DOWN
	DASH  = LEFT | RIGHT
	F     = RIGHT | DOWN
	SEVEN = LEFT | DOWN
	L     = UP | RIGHT
	J     = UP | LEFT
)

var height, width int
var blocks int

func get_trace(b byte) Trace {
	t := Trace{b: b}
	switch t.b {
	case '|':
		t.connections = BAR
	case '-':
		t.connections = DASH
	case 'F':
		t.connections = F
	case '7':
		t.connections = SEVEN
	case 'L':
		t.connections = L
	case 'J':
		t.connections = J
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

				available := 0
				connected := 0

				if y > 0 && grid[y-1][x].b != '#' {
					if grid[y-1][x].connections&DOWN != 0 {
						connected |= UP
						available |= UP
					} else if grid[y-1][x].b == '.' {
						available |= UP
					}
				}

				if x < width-1 && grid[y][x+1].b != '#' {
					if grid[y][x+1].connections&LEFT != 0 {
						connected |= RIGHT
						available |= RIGHT
					} else if grid[y][x+1].b == '.' {
						available |= RIGHT
					}
				}

				if y < height-1 && grid[y+1][x].b != '#' {
					if grid[y+1][x].connections&UP != 0 {
						connected |= DOWN
						available |= DOWN
					} else if grid[y+1][x].b == '.' {
						available |= DOWN
					}
				}

				if x > 0 && grid[y][x-1].b != '#' {
					if grid[y][x-1].connections&RIGHT != 0 {
						connected |= LEFT
						available |= LEFT
					} else if grid[y][x-1].b == '.' {
						available |= LEFT
					}

				}

				trace := Trace{}
				switch connected {
				case L:
					trace = get_trace('L')
				case BAR:
					trace = get_trace('|')
				case J:
					trace = get_trace('J')
				case F:
					trace = get_trace('F')
				case DASH:
					trace = get_trace('-')
				case SEVEN:
					trace = get_trace('7')
				default:
					switch available {
					case L:
						trace = get_trace('L')
					case BAR:
						trace = get_trace('|')
					case J:
						trace = get_trace('J')
					case F:
						trace = get_trace('F')
					case DASH:
						trace = get_trace('-')
					case SEVEN:
						trace = get_trace('7')
					}
				}

				if trace.connections != 0 {
					grid[y][x] = trace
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
	dir := 0
	if start.connections&LEFT != 0 {
		dir = LEFT
		x--
	} else if start.connections&RIGHT != 0 {
		dir = RIGHT
		x++
	} else if start.connections&UP != 0 {
		dir = UP
		y--
	} else if start.connections&DOWN != 0 {
		dir = DOWN
		y++
	}

	for !(x == start_x && y == start_y) {
		trace := grid[y][x]
		if trace.connections&LEFT != 0 && dir != RIGHT {
			x--
			dir = LEFT
		} else if trace.connections&RIGHT != 0 && dir != LEFT {
			x++
			dir = RIGHT
		} else if trace.connections&UP != 0 && dir != DOWN {
			y--
			dir = UP
		} else if trace.connections&DOWN != 0 && dir != UP {
			y++
			dir = DOWN
		} else {
			return true // incomplete loop
		}
		path++
	}

	return path == width*height-blocks
}

func valid(grid [][]Trace, x int, y int) bool {
	trace := grid[y][x]
	if x == 0 && (trace.connections&LEFT) != 0 {
		return false
	}
	if x == width-1 && (trace.connections&RIGHT) != 0 {
		return false
	}

	if y == 0 && (trace.connections&UP) != 0 {
		return false
	}
	if y == height-1 && (trace.connections&DOWN) != 0 {
		return false
	}

	if x > 0 && grid[y][x-1].b != '.' {
		left_trace := grid[y][x-1]
		if trace.connections&LEFT != 0 && left_trace.connections&RIGHT == 0 {
			return false
		}
		if trace.connections&LEFT == 0 && left_trace.connections&RIGHT != 0 {
			return false
		}
	}
	if x < width-1 && grid[y][x+1].b != '.' {
		right_trace := grid[y][x+1]
		if trace.connections&RIGHT != 0 && right_trace.connections&LEFT == 0 {
			return false
		}
		if trace.connections&RIGHT == 0 && right_trace.connections&LEFT != 0 {
			return false
		}
	}
	if y > 0 && grid[y-1][x].b != '.' {
		up_trace := grid[y-1][x]
		if trace.connections&UP != 0 && up_trace.connections&DOWN == 0 {
			return false
		}
		if trace.connections&UP == 0 && up_trace.connections&DOWN != 0 {
			return false
		}
	}
	if y < height-1 && grid[y+1][x].b != '.' {
		down_trace := grid[y+1][x]
		if trace.connections&DOWN != 0 && down_trace.connections&UP == 0 {
			return false
		}
		if trace.connections&DOWN == 0 && down_trace.connections&UP != 0 {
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
