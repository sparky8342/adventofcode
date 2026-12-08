package day7

import "testing"

var data = []string{
	"A is at 10606,13707",
	"B is +17,-161 from A",
	"C is -91,+60 from D",
	"E is at 10379,13888",
	"G is +0,-0 from H",
	"SHOVEL is between F and C",
	"F is at 9960,13817",
	"D is between E and B",
}

func Test1(t *testing.T) {
	instructions := parse_data(data)
	results := z3_solve(instructions)

	got := get_location(results, "SHOVEL")
	want := "10185,13797"

	if want != got {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
