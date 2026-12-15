package day10

import (
	"fmt"
	"hash/fnv"
	"loader"
	"sort"
	"strconv"
	"strings"
)

type Pos struct {
	x int
	y int
}

type Entry struct {
	pos   Pos
	steps int
}

type EntryM struct {
	positions []int
	steps     int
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

func hash(positions []int) uint64 {
	sort.Slice(positions, func(i, j int) bool {
		return positions[i] < positions[j]
	})
	strs := make([]string, len(positions))
	for i, position := range positions {
		strs[i] = strconv.Itoa(position)
	}
	str := strings.Join(strs, ":")
	h := fnv.New64a()
	h.Write([]byte(str))
	return h.Sum64()
}

func fewest_simultaneous_moves(grid []string) int {
	height := len(grid)
	width := len(grid[0])

	robots := []int{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] == '@' {
				robots = append(robots, y*width+x)
			}
		}
	}

	queue := []EntryM{EntryM{positions: robots}}
	visited := map[uint64]struct{}{hash(robots): struct{}{}}

	for len(queue) > 0 {
		entry := queue[0]
		queue = queue[1:]

		end := true
		for _, position := range entry.positions {
			x, y := position%width, position/width
			if grid[y][x] != 'S' {
				end = false
				break
			}
		}
		if end {
			return entry.steps
		}

		for _, dir := range dirs {
			any_moved := false

			next_positions := make([]int, len(entry.positions))
			copy(next_positions, entry.positions)
			for i := 0; i < len(next_positions); i++ {
				x, y := next_positions[i]%width, next_positions[i]/width
				next_x, next_y := x+dir.dx, y+dir.dy
				if grid[next_y][next_x] != '#' {
					next_positions[i] = next_y*width + next_x
					any_moved = true
				}
			}

			if !any_moved {
				continue
			}

			h := hash(next_positions)

			if _, ok := visited[h]; !ok {
				queue = append(queue, EntryM{positions: next_positions, steps: entry.steps + 1})
				visited[h] = struct{}{}
			}
		}
	}

	return -1
}

func fewest_simultaneous(data [][]string) int {
	ans := 1
	for _, grid := range data {
		f := fewest_simultaneous_moves(grid)
		fmt.Println(f)
		ans *= f
	}
	return ans
}

func Run() {
	loader.Day = 10
	data := loader.GetStringGroups()

	part1 := fewest(data)
	part2 := fewest_simultaneous(data)

	fmt.Printf("%d %d\n", part1, part2)
}
