package day2

import (
	"fmt"
	"loader"
)

func move_robot(program []byte) int {
	waypoints := []byte("roygbv")
	pos := 0

	moves := 0
	for _, wp := range program {
		pos = (pos + 1) % len(waypoints)
		moves++
		for waypoints[pos] != wp {
			pos = (pos + 1) % len(waypoints)
			moves++
		}
	}

	return moves
}

func submod(n int, m int) int {
	n %= m
	if n < 0 {
		n += m
	}
	return n
}

func max_move_robot(program []byte) int {
	waypoints := []byte("roygbv")

	steps := map[byte]int{}
	for _, wp := range program {
		steps[wp]++
	}

	pos := 0
	moves := 0

	for len(steps) > 0 {
		for i := 0; i > len(waypoints)*-1; i-- {
			colour := waypoints[submod((pos+i), len(waypoints))]
			if amount, ok := steps[colour]; ok {
				moves += len(waypoints) + i
				if amount == 1 {
					delete(steps, colour)
				} else {
					steps[colour]--
				}
				pos = submod((pos + i), len(waypoints))
				break
			}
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
