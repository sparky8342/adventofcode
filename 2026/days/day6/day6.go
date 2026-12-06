package day6

import (
	"fmt"
	"loader"
	"math"
	"strconv"
	"strings"
)

func parse_data(data []string) map[int]map[int]struct{} {
	lights := map[int]map[int]struct{}{}

	for _, line := range data {
		parts := strings.Split(line, "-")
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		if _, ok := lights[id]; !ok {
			lights[id] = map[int]struct{}{}
		}

		for _, conn_str := range strings.Split(parts[1], ",") {
			conn_id, err := strconv.Atoi(conn_str)
			if err != nil {
				panic(err)
			}
			if _, ok := lights[conn_id]; !ok {
				lights[conn_id] = map[int]struct{}{}
			}
			lights[id][conn_id] = struct{}{}
			lights[conn_id][id] = struct{}{}
		}
	}

	return lights
}

func copy_lights(lights map[int]map[int]struct{}) map[int]map[int]struct{} {
	cpy := map[int]map[int]struct{}{}
	for id, connections := range lights {
		cpy[id] = map[int]struct{}{}
		for id2 := range connections {
			cpy[id][id2] = struct{}{}
		}
	}
	return cpy
}

func find_centre(lights map[int]map[int]struct{}) int {
	for len(lights) > 1 {
		// delete lights with smallest no of connections
		// until one is left
		smallest := 99999
		smallest_ids := []int{}

		for id, connections := range lights {
			if len(connections) < smallest {
				smallest = len(connections)
				smallest_ids = []int{id}
			} else if len(connections) == smallest {
				smallest_ids = append(smallest_ids, id)
			}
		}
		for _, id := range smallest_ids {
			delete(lights, id)
			for id2 := range lights {
				if _, ok := lights[id2][id]; ok {
					delete(lights[id2], id)
				}
			}
		}
	}

	for id := range lights {
		return id
	}

	return -1
}

func connects_to(lights map[int]map[int]struct{}, ids []int, max_connections int) int {
	for light_id, connections := range lights {
		if len(connections) > max_connections {
			continue
		}
		found := true
		for _, id := range ids {
			if _, ok := connections[id]; !ok {
				found = false
				break
			}
		}
		if found {
			return light_id
		}
	}
	return -1
}

func rotate_grid(grid [][]int) [][]int {
	l := len(grid)

	new_grid := make([][]int, l)
	for i := range new_grid {
		new_grid[i] = make([]int, l)
	}

	for y := 0; y < l; y++ {
		for x := 0; x < l; x++ {
			new_grid[y][x] = grid[x][l-y-1]
		}
	}

	return new_grid
}

func flip_grid(grid [][]int) [][]int {
	l := len(grid)

	new_grid := make([][]int, l)
	for i := range new_grid {
		new_grid[i] = make([]int, l)
	}

	for y := 0; y < l; y++ {
		for x := 0; x < l; x++ {
			new_grid[l-y-1][x] = grid[y][x]
		}
	}

	return new_grid
}

func light_coordinates(lights map[int]map[int]struct{}, coords [][]int, target_id int) string {
	l := int(math.Sqrt(float64(len(lights))))

	grid := make([][]int, l)
	for i := range grid {
		grid[i] = make([]int, l)
	}

	// find a corner to start with
	var id int
	for id = range lights {
		if len(lights[id]) == 2 {
			grid[0][0] = id
			break
		}
	}
	delete(lights, id)

	// top row
	for x := 1; x < l; x++ {
		id := connects_to(lights, []int{grid[0][x-1]}, 3)
		grid[0][x] = id
		delete(lights, id)
	}

	for y := 1; y < l; y++ {
		id := connects_to(lights, []int{grid[y-1][0]}, 3)
		grid[y][0] = id
		delete(lights, id)

		for x := 1; x < l; x++ {
			id := connects_to(lights, []int{grid[y-1][x], grid[y][x-1]}, 4)
			grid[y][x] = id
			delete(lights, id)
		}
	}

	relative_coords := [][]int{
		[]int{coords[1][0] - coords[0][0], coords[1][1] - coords[0][1]},
		[]int{coords[2][0] - coords[0][0], coords[2][1] - coords[0][1]},
	}

	target := []int{}

outer:
	for i := 0; i < 8; i++ {
		grid = rotate_grid(grid)

		if i == 4 {
			grid = flip_grid(grid)
		}

		current_coords := make([][]int, 3)
		for y := 0; y < l; y++ {
			for x := 0; x < l; x++ {
				if grid[y][x] >= 1 && grid[y][x] <= 3 {
					current_coords[grid[y][x]-1] = []int{x, y}
				} else if grid[y][x] == target_id {
					target = []int{x, y}
				}
			}
		}

		current_relative_coords := [][]int{
			[]int{current_coords[1][0] - current_coords[0][0], current_coords[1][1] - current_coords[0][1]},
			[]int{current_coords[2][0] - current_coords[0][0], current_coords[2][1] - current_coords[0][1]},
		}

		for i := 0; i <= 1; i++ {
			if relative_coords[i][0] != current_relative_coords[i][0] || relative_coords[i][1] != current_relative_coords[i][1] {
				continue outer
			}
		}

		target[0] += coords[0][0] - current_coords[0][0]
		target[1] += coords[0][1] - current_coords[0][1]
		break

	}

	return fmt.Sprintf("%d,%d", target[0], target[1])
}

func Run() {
	loader.Day = 6
	data := loader.GetStrings()
	lights := parse_data(data)

	part1 := find_centre(copy_lights(lights))

	coords := [][]int{[]int{47, 30}, []int{29, 59}, []int{56, 35}}

	part2 := light_coordinates(lights, coords, 2026)

	fmt.Printf("%d %s\n", part1, part2)
}
