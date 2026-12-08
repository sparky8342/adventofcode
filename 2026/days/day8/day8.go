package day8

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

type Parameters struct {
	seed   []byte
	start  int
	length int
}

func parse_data(data []string) Parameters {
	seed := []byte(strings.Split(data[0], " ")[1])
	start, err := strconv.Atoi(strings.Split(data[1], " ")[2])
	if err != nil {
		panic(err)
	}
	length, err := strconv.Atoi(strings.Split(data[2], " ")[2])
	if err != nil {
		panic(err)
	}
	return Parameters{seed: seed, start: start, length: length}
}

func calculate_password(parameters Parameters) string {
	ans := []byte{}
	for i := parameters.start; i < parameters.start+parameters.length; i++ {
		pos := i
		for pos >= len(parameters.seed)+1 {
			password_len := len(parameters.seed) + 1
			step := 1
			for {
				if password_len > pos {
					back := password_len - pos - 1
					pos = step - 1 + back
					break
				}
				password_len += step
				step++
			}
		}
		ans = append(ans, parameters.seed[pos-1])
	}
	return string(ans)
}

func Run() {
	loader.Day = 8
	data := loader.GetStrings()
	parameters := parse_data(data)

	part1 := calculate_password(parameters)

	parameters.start += 100000000000000
	part2 := calculate_password(parameters)

	fmt.Printf("%s %s\n", part1, part2)
}
