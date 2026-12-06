package day6

import "testing"

func Test1(t *testing.T) {
	data := []string{
		"7-8",
		"6-9,8",
		"1-4,6",
		"5-7,6,2",
		"9-2,4",
		"3-1",
		"8-3",
	}

	lights := parse_data(data)

	got := find_centre(lights)
	want := 6

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
