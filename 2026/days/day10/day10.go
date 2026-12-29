package day10

import (
	"container/heap"
	"fmt"
	"hash/fnv"
	"loader"
	"strconv"
	"strings"
)

var height, width int

type PriorityQueue []*EntryM

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].priority == pq[j].priority {
		return pq[i].steps < pq[j].steps
	} else {
		return pq[i].priority < pq[j].priority
	}
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	item := x.(*EntryM)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // avoid memory leak
	*pq = old[0 : n-1]
	return item
}

type Pos struct {
	x int
	y int
}

type Entry struct {
	pos   Pos
	steps int
}

type EntryM struct {
	positions []Pos
	priority  int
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

func hash(positions []Pos) uint32 {
	strs := make([]string, len(positions))
	for i, position := range positions {
		strs[i] = fmt.Sprintf("%s_%s", strconv.Itoa(position.x), strconv.Itoa(position.y))
	}
	str := strings.Join(strs, ":")
	h := fnv.New32a()
	h.Write([]byte(str))
	return h.Sum32()
}

func get_priority(positions []Pos, distances [][]int) int {
	max_dist := 0
	for _, pos := range positions {
		dist := distances[pos.y][pos.x]
		if dist > max_dist {
			max_dist = dist
		}
	}
	return max_dist
}

func distances_grid(grid []string, targets []Pos) [][]int {
	distances := make([][]int, height)
	for y := range distances {
		distances[y] = make([]int, width)
	}

	queue := []Entry{}
	visited := map[Pos]struct{}{}

	for _, target := range targets {
		queue = append(queue, Entry{pos: target})
		visited[target] = struct{}{}
	}

	for len(queue) > 0 {
		entry := queue[0]
		queue = queue[1:]

		pos := entry.pos
		distances[pos.y][pos.x] = entry.steps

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

	return distances
}

func fewest_simultaneous_moves(grid []string) int {
	height = len(grid)
	width = len(grid[0])

	robots := []Pos{}
	targets := []Pos{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] == '@' {
				robots = append(robots, Pos{x: x, y: y})
			} else if grid[y][x] == 'S' {
				targets = append(targets, Pos{x: x, y: y})
			}
		}
	}

	distances := distances_grid(grid, targets)

	queue := make(PriorityQueue, 1)
	queue[0] = &EntryM{positions: robots}
	heap.Init(&queue)

	visited := map[uint32]int{hash(robots): 0}

	for queue.Len() > 0 {
		entry := heap.Pop(&queue).(*EntryM)

		end := true
		for _, pos := range entry.positions {
			if grid[pos.y][pos.x] != 'S' {
				end = false
				break
			}
		}
		if end {
			return entry.steps
		}

		for _, dir := range dirs {
			any_moved := false

			next_positions := make([]Pos, len(entry.positions))
			copy(next_positions, entry.positions)
			for i := 0; i < len(next_positions); i++ {
				next_x, next_y := next_positions[i].x+dir.dx, next_positions[i].y+dir.dy
				if grid[next_y][next_x] != '#' {
					next_positions[i].x = next_x
					next_positions[i].y = next_y
					any_moved = true
				}
			}

			if !any_moved {
				continue
			}

			h := hash(next_positions)

			if val, ok := visited[h]; !ok || val > entry.steps+1 {
				priority := get_priority(next_positions, distances) + entry.steps + 1
				heap.Push(&queue, &EntryM{
					positions: next_positions,
					priority:  priority,
					steps:     entry.steps + 1,
				})
				visited[h] = entry.steps + 1
			}
		}
	}

	return -1
}

func fewest_simultaneous(data [][]string) int {
	ans := 1
	for _, grid := range data {
		ans *= fewest_simultaneous_moves(grid)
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
