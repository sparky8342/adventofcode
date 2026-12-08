package day7

import (
	"fmt"
	"github.com/aclements/go-z3/z3"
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

func find_location_z3(instructions []interface{}, location string) string {
	ctx := z3.NewContext(nil)
	s := z3.NewSolver(ctx)

	for _, ins := range instructions {
		switch ins.(type) {
		case Position:
			x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Position).name))
			y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Position).name))
			s.Assert(x_name.Eq(ctx.FromInt(int64(ins.(Position).coords[0]), ctx.RealSort()).(z3.Real)))
			s.Assert(y_name.Eq(ctx.FromInt(int64(ins.(Position).coords[1]), ctx.RealSort()).(z3.Real)))
		case Relative:
			x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Relative).name))
			y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Relative).name))
			from_x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Relative).from))
			from_y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Relative).from))
			s.Assert(x_name.Eq(from_x_name.Add(ctx.FromInt(int64(ins.(Relative).coords[0]), ctx.RealSort()).(z3.Real))))
			s.Assert(y_name.Eq(from_y_name.Add(ctx.FromInt(int64(ins.(Relative).coords[1]), ctx.RealSort()).(z3.Real))))
		case Between:
			x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Between).name))
			y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Between).name))
			from_x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Between).from))
			from_y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Between).from))
			to_x_name := ctx.RealConst(fmt.Sprintf("%s_x", ins.(Between).to))
			to_y_name := ctx.RealConst(fmt.Sprintf("%s_y", ins.(Between).to))
			s.Assert(x_name.Eq((from_x_name.Add(to_x_name)).Div(ctx.FromInt(int64(2), ctx.RealSort()).(z3.Real))))
			s.Assert(y_name.Eq((from_y_name.Add(to_y_name)).Div(ctx.FromInt(int64(2), ctx.RealSort()).(z3.Real))))
		}
	}

	sat, err := s.Check()
	if !sat {
		panic("z3 not satisfied")
	}
	if err != nil {
		panic(err)
	}

	model := s.Model()
	x, y := "", ""
	for _, line := range strings.Split(model.String(), "\n") {
		parts := strings.Split(line, " -> ")
		if parts[0] == fmt.Sprintf("%s_x", location) {
			x = parts[1][:len(parts[1])-2]
		} else if parts[0] == fmt.Sprintf("%s_y", location) {
			y = parts[1][:len(parts[1])-2]
		}
	}

	return fmt.Sprintf("%s,%s", x, y)
}

func Run() {
	loader.Day = 7
	data := loader.GetStrings()
	instructions := parse_data(data)

	part1 := find_location_z3(instructions, "SHOVEL")
	part2 := find_location_z3(instructions, "X")

	fmt.Printf("%s %s\n", part1, part2)
}
