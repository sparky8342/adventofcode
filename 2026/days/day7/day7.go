package day7

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

type Position struct {
	name   string
	coords [2]int
}

type Relative struct {
	name   string
	from   string
	coords [2]int
}

type Between struct {
	name string
	from string
	to   string
}

func str_to_coords(str string) [2]int {
	coords := [2]int{}
	for i, s := range strings.Split(str, ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		coords[i] = n
	}
	return coords
}

func parse_data(data []string) []interface{} {
	instructions := []interface{}{}

	for _, line := range data {
		parts := strings.Split(line, " ")
		if parts[1] == "is" && parts[2] == "at" {
			instructions = append(instructions, Position{
				name:   parts[0],
				coords: str_to_coords(parts[3]),
			})
		} else if parts[3] == "from" {
			instructions = append(instructions, Relative{
				name:   parts[0],
				from:   parts[4],
				coords: str_to_coords(parts[2]),
			})
		} else if parts[2] == "between" {
			instructions = append(instructions, Between{
				name: parts[0],
				from: parts[3],
				to:   parts[5],
			})
		}
	}

	return instructions
}

func between(a, b int) int {
	if a > b {
		a, b = b, a
	}
	return a + (b-a)/2
}

func find_location(instructions []interface{}, location string) string {
	locations := map[string][2]int{}

	for {
		next_instructions := []interface{}{}

		for _, ins := range instructions {
			switch ins.(type) {
			case Position:
				locations[ins.(Position).name] = ins.(Position).coords
			case Relative:
				if location, ok := locations[ins.(Relative).from]; ok {
					locations[ins.(Relative).name] = [2]int{
						location[0] + ins.(Relative).coords[0],
						location[1] + ins.(Relative).coords[1],
					}
				} else {
					next_instructions = append(next_instructions, ins)
				}
			case Between:
				from_location, ok := locations[ins.(Between).from]
				to_location, ok2 := locations[ins.(Between).to]
				if ok && ok2 {
					locations[ins.(Between).name] = [2]int{
						between(from_location[0], to_location[0]),
						between(from_location[1], to_location[1]),
					}
				} else {
					next_instructions = append(next_instructions, ins)
				}
			}
		}

		if coords, ok := locations[location]; ok {
			return fmt.Sprintf("%d,%d", coords[0], coords[1])
		}

		instructions = next_instructions
	}

	return "-1, -1"
}

func Run() {
	loader.Day = 7
	data := loader.GetStrings()
	instructions := parse_data(data)

	part1 := find_location(instructions, "SHOVEL")

	fmt.Printf("%s %d\n", part1, -1)
}
