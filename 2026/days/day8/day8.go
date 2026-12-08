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
	password := parameters.seed

	for step := 1; ; step++ {
		chunk := password[step-1 : step-1+step]
		for i := len(chunk) - 1; i >= 0; i-- {
			password = append(password, chunk[i])
		}
		if len(password) >= parameters.start+parameters.length {
			break
		}
	}

	return string(password[parameters.start-1 : parameters.start-1+parameters.length])
}

func Run() {
	loader.Day = 8
	data := loader.GetStrings()
	parameters := parse_data(data)

	part1 := calculate_password(parameters)

	fmt.Printf("%s %d\n", part1, -1)
}
