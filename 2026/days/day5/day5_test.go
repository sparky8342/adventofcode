package day5

import "testing"

var data = []byte("[9] [*9] [/2] [1->9] [oct] [bksp]")

func Test1(t *testing.T) {
	buttons := parse_data(data)

	got := find_numbers(buttons)
	want := 4268  

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
