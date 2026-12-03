package day2

import (
	"fmt"
	"loader"
)

func move_robot(program []byte) int {
	waypoints := []byte("roygbv")
	l := len(waypoints)
	pos := 0

	moves := 0
	for _, wp := range program {
		pos = (pos + 1) % l
		moves++
		for waypoints[pos] != wp {
			pos = (pos + 1) % l
			moves++
		}
	}

	return moves
}

func max_move_robot(program []byte) int {
	waypoints := []byte("rvbgyo")
	l := len(waypoints)

	steps := map[byte]int{}
	for _, wp := range program {
		steps[wp]++
	}

	moves := 0

	gap := 0
	for _, wp := range waypoints {
		if amount, ok := steps[wp]; ok {
			if gap == 0 {
				moves += amount * l
			} else {
				moves += (amount-1)*l + gap
			}
			gap = 5
		} else {
			gap--
		}
	}

	return moves
}

func Run() {
	loader.Day = 2
	program := loader.GetOneLine()
	part1 := move_robot(program)
	part2 := max_move_robot(program)

	fmt.Printf("%d %d\n", part1, part2)
}
