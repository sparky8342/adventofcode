package day2

import (
	"fmt"
	"loader"
)

func move_robot(program []byte) int {
	waypoints := []byte("roygbv")
	pos := 0

	moves := 0
	for _, w := range program {
		pos = (pos + 1) % len(waypoints)
		moves++
		for waypoints[pos] != w {
			pos = (pos + 1) % len(waypoints)
			moves++
		}
	}

	return moves
}

func Run() {
	loader.Day = 2
	program := loader.GetOneLine()
	part1 := move_robot(program)

	fmt.Printf("%d %d\n", part1, -1)
}
