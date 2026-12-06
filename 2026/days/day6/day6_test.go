package day6

import "testing"

var data = []string{
	"7-8",
	"6-9,8",
	"1-4,6",
	"5-7,6,2",
	"9-2,4",
	"3-1",
	"8-3",
}

func Test1(t *testing.T) {
	lights := parse_data(data)
	coords := [][]int{[]int{11, 20}, []int{10, 22}, []int{12, 20}}

	centre, location := light_coordinates(lights, coords, 7)

	want := 6
	if centre != want {
		t.Errorf("got %d, wanted %d", centre, want)
	}

	want_location := "12,22"
	if location != want_location {
		t.Errorf("got %s, wanted %s", location, want_location)
	}
}
