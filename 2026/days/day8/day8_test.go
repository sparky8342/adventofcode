package day8

import "testing"

var data = []string{
	"Seed: abcde",
	"Password start: 60",
	"Password length: 8",
}

func Test1(t *testing.T) {
	parameters := parse_data(data)

	got := calculate_password(parameters)
	want := "dceacbed"

	if want != got {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
