package day11

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

type Instruction struct {
	n      int
	op     byte
	cond_n int
	cond   byte
}

func parse_data(data []string) []Instruction {
	program := []Instruction{}
	var err error
	for _, line := range data {
		instruction := Instruction{}
		parts := strings.Split(line, " ")
		if len(parts) == 9 {
			instruction.cond_n, err = strconv.Atoi(parts[8])
			if err != nil {
				panic(err)
			}
			instruction.cond = parts[7][0]
		} else {
			instruction.cond = ' '
		}
		instruction.op = parts[3][0]
		if instruction.op == '+' {
			instruction.n, err = strconv.Atoi(parts[4])
			if err != nil {
				panic(err)
			}
		} else if instruction.op == '-' {
			instruction.n, err = strconv.Atoi(parts[2])
			if err != nil {
				panic(err)
			}
		}
		program = append(program, instruction)
	}
	return program
}

func run_program(program []Instruction, acc int) int {
	for _, instruction := range program {
		if instruction.cond == '>' && acc <= instruction.cond_n {
			continue
		} else if instruction.cond == '<' && acc >= instruction.cond_n {
			continue
		}
		if instruction.op == '+' {
			acc += instruction.n
		} else if instruction.op == '-' {
			acc = instruction.n - acc
		}
	}
	return acc
}

func Run() {
	loader.Day = 11
	data := loader.GetStrings()
	program := parse_data(data)

	part1 := run_program(program, 2026)

	fmt.Printf("%d %d\n", part1, -1)
}
