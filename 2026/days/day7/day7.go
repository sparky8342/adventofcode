package day7

import (
	"fmt"
	"github.com/aclements/go-z3/z3"
	"loader"
	"strconv"
	"strings"
)

type Position struct {
	name string
	x    int
	y    int
}

type Relative struct {
	name string
	from string
	x    int
	y    int
}

type Between struct {
	name string
	from string
	to   string
}

func str_to_coords(str string) (int, int) {
	coords := [2]int{}
	for i, s := range strings.Split(str, ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		coords[i] = n
	}
	return coords[0], coords[1]
}

func parse_data(data []string) []interface{} {
	instructions := []interface{}{}

	for _, line := range data {
		parts := strings.Split(line, " ")
		if parts[1] == "is" && parts[2] == "at" {
			x, y := str_to_coords(parts[3])
			instructions = append(instructions, Position{
				name: parts[0],
				x:    x,
				y:    y,
			})
		} else if parts[3] == "from" {
			x, y := str_to_coords(parts[2])
			instructions = append(instructions, Relative{
				name: parts[0],
				from: parts[4],
				x:    x,
				y:    y,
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

func z3_x_name(ctx *z3.Context, name string) z3.Real {
	return ctx.RealConst(fmt.Sprintf("%s_x", name))
}

func z3_y_name(ctx *z3.Context, name string) z3.Real {
	return ctx.RealConst(fmt.Sprintf("%s_y", name))
}

func z3_solve(instructions []interface{}) map[string]string {
	ctx := z3.NewContext(nil)
	s := z3.NewSolver(ctx)

	for _, ins := range instructions {
		switch ins.(type) {
		case Position:
			x_name := z3_x_name(ctx, ins.(Position).name)
			y_name := z3_y_name(ctx, ins.(Position).name)
			s.Assert(x_name.Eq(ctx.FromInt(int64(ins.(Position).x), ctx.RealSort()).(z3.Real)))
			s.Assert(y_name.Eq(ctx.FromInt(int64(ins.(Position).y), ctx.RealSort()).(z3.Real)))
		case Relative:
			x_name := z3_x_name(ctx, ins.(Relative).name)
			y_name := z3_y_name(ctx, ins.(Relative).name)
			from_x_name := z3_x_name(ctx, ins.(Relative).from)
			from_y_name := z3_y_name(ctx, ins.(Relative).from)
			s.Assert(x_name.Eq(from_x_name.Add(ctx.FromInt(int64(ins.(Relative).x), ctx.RealSort()).(z3.Real))))
			s.Assert(y_name.Eq(from_y_name.Add(ctx.FromInt(int64(ins.(Relative).y), ctx.RealSort()).(z3.Real))))
		case Between:
			x_name := z3_x_name(ctx, ins.(Between).name)
			y_name := z3_y_name(ctx, ins.(Between).name)
			from_x_name := z3_x_name(ctx, ins.(Between).from)
			from_y_name := z3_y_name(ctx, ins.(Between).from)
			to_x_name := z3_x_name(ctx, ins.(Between).to)
			to_y_name := z3_y_name(ctx, ins.(Between).to)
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

	results := map[string]string{}
	str := s.Model().String()
	str = str[0 : len(str)-1]
	for _, line := range strings.Split(str, "\n") {
		parts := strings.Split(line, " -> ")
		results[parts[0]] = parts[1]
	}
	return results
}

func get_location(results map[string]string, name string) string {
	x := results[fmt.Sprintf("%s_x", name)]
	y := results[fmt.Sprintf("%s_y", name)]
	x = x[0 : len(x)-2]
	y = y[0 : len(y)-2]
	return fmt.Sprintf("%s,%s", x, y)
}

func Run() {
	loader.Day = 7
	data := loader.GetStrings()
	instructions := parse_data(data)
	results := z3_solve(instructions)

	part1 := get_location(results, "SHOVEL")
	part2 := get_location(results, "X")

	fmt.Printf("%s %s\n", part1, part2)
}
