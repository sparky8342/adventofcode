package day10

import (
	"fmt"
	"loader"
)

type Pos struct {
	x int
	y int
}

type Entry struct {
	pos   Pos
	steps int
}

type Dir struct {
	dx int
	dy int
}

var dirs [4]Dir

func init() {
	dirs = [4]Dir{
		Dir{dx: +1, dy: +0},
		Dir{dx: -1, dy: +0},
		Dir{dx: +0, dy: +1},
		Dir{dx: +0, dy: -1},
	}
}

func fewest_moves(grid []string) int {
	height := len(grid)
	width := len(grid[0])

	robots := []Pos{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] == '@' {
				robots = append(robots, Pos{x: x, y: y})
			}
		}
	}

	moves := 0
	for _, robot := range robots {
		start := robot
		queue := []Entry{Entry{pos: start}}
		visited := map[Pos]struct{}{start: struct{}{}}

		for len(queue) > 0 {
			entry := queue[0]
			queue = queue[1:]

			pos := entry.pos

			if grid[pos.y][pos.x] == 'S' {
				moves += entry.steps
				break
			}

			for _, dir := range dirs {
				next_pos := Pos{x: pos.x + dir.dx, y: pos.y + dir.dy}
				if grid[next_pos.y][next_pos.x] == '#' {
					continue
				}
				if _, ok := visited[next_pos]; !ok {
					queue = append(queue, Entry{pos: next_pos, steps: entry.steps + 1})
					visited[next_pos] = struct{}{}
				}
			}
		}
	}

	return moves
}

func fewest(data [][]string) int {
	ans := 1
	for _, grid := range data {
		ans *= fewest_moves(grid)
	}
	return ans
}

func Run() {
	loader.Day = 10
	data := loader.GetStringGroups()
	part1 := fewest(data)

	fmt.Printf("%d %d\n", part1, -1)
}
