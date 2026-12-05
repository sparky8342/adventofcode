package day5

import (
	"fmt"
	"loader"
	"strconv"
	"strings"
)

type Append struct {
	n int
}

type Multiply struct {
	n int
}

type Divide struct {
	n int
}

type Replace struct {
	from string
	to   string
}

type Oct struct {
}

type Bksp struct {
}

func parse_data(data []byte) []interface{} {
	buttons := []interface{}{}

	for _, str := range strings.Split(string(data), " ") {
		str = str[1 : len(str)-1]
		if len(str) == 1 {
			buttons = append(buttons, Append{n: int(str[0] - '0')})
		} else if str[0] == '*' {
			n, err := strconv.Atoi(str[1:])
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, Multiply{n: n})
		} else if str[0] == '/' {
			n, err := strconv.Atoi(str[1:])
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, Divide{n: n})
		} else if str[1] == '-' {
			buttons = append(buttons, Replace{from: str[0:1], to: str[3:4]})
		} else if str == "oct" {
			buttons = append(buttons, Oct{})
		} else if str == "bksp" {
			buttons = append(buttons, Bksp{})
		}
	}

	return buttons
}

func find_numbers(buttons []interface{}, unlimited bool) int {
	numbers := map[int]struct{}{}
	dfs(buttons, 0, 0, numbers, unlimited)
	total := 0
	for n := range numbers {
		total += n
	}
	return total
}

func dfs(buttons []interface{}, current int, presses int, numbers map[int]struct{}, unlimited bool) {
	if current > 9999 {
		return
	}

	if unlimited {
		if _, ok := numbers[current]; ok {
			return
		}
	}
	numbers[current] = struct{}{}

	if !unlimited && presses == 3 {
		return
	}

	for _, button := range buttons {
		switch button.(type) {
		case Append:
			dfs(buttons, current*10+button.(Append).n, presses+1, numbers, unlimited)
		case Multiply:
			dfs(buttons, current*button.(Multiply).n, presses+1, numbers, unlimited)
		case Divide:
			dfs(buttons, current/button.(Divide).n, presses+1, numbers, unlimited)
		case Replace:
			str := strconv.Itoa(current)
			str = strings.Replace(str, button.(Replace).from, button.(Replace).to, -1)
			n, err := strconv.Atoi(str)
			if err != nil {
				panic(err)
			}
			if n != current {
				dfs(buttons, n, presses+1, numbers, unlimited)
			}
		case Oct:
			oct_str := fmt.Sprintf("%o", current)
			n, err := strconv.Atoi(oct_str)
			if err != nil {
				panic(err)
			}
			if n != current {
				dfs(buttons, n, presses+1, numbers, unlimited)
			}
		case Bksp:
			if current > 0 {
				dfs(buttons, current/10, presses+1, numbers, unlimited)
			}
		}
	}
}

func Run() {
	loader.Day = 5
	data := loader.GetOneLine()
	buttons := parse_data(data)

	part1 := find_numbers(buttons, false)
	part2 := find_numbers(buttons, true)

	fmt.Printf("%d %d\n", part1, part2)
}
