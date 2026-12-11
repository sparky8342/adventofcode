package day11

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

func run_program(program []string, acc int) int {
	for _, line := range program {
		parts := strings.Split(line, " ")
		if len(parts) == 9 {
			n, err := strconv.Atoi(parts[8])
			if err != nil {
				panic(err)
			}
			if parts[7] == "<" && acc >= n {
				continue
			} else if parts[7] == ">" && acc <= n {
				continue
			}
		}
		if parts[3] == "+" {
			n, err := strconv.Atoi(parts[4])
			if err != nil {
				panic(err)
			}
			acc += n
		} else if parts[3] == "-" {
			n, err := strconv.Atoi(parts[2])
			if err != nil {
				panic(err)
			}
			acc = n - acc
		}
	}
	return acc
}

func Run() {
	loader.Day = 11
	program := loader.GetStrings()
	part1 := run_program(program, 2026)

	fmt.Printf("%d %d\n", part1, -1)
}
