package day6

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

/*
type Light struct {
	id          int
	connections []int
}
*/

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

func find_centre(lights map[int]map[int]struct{}) int {
	for len(lights) > 1 {
		// delete lights with smallest no of connections
		// until 1 is left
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

func Run() {
	loader.Day = 6
	data := loader.GetStrings()
	lights := parse_data(data)

	part1 := find_centre(lights)

	fmt.Printf("%d %d\n", part1, -1)
}
