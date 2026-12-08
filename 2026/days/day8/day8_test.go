package day8

import "testing"

func Test1(t *testing.T) {
	data := []string{
		"Seed: abcde",
		"Password start: 60",
		"Password length: 8",
	}

	parameters := parse_data(data)

	got := calculate_password(parameters)
	want := "dceacbed"

	if want != got {
		t.Errorf("got %s, wanted %s", got, want)
	}
}

func Test2(t *testing.T) {
	data := []string{
		"Seed: abcde",
		"Password start: 100000000000060",
		"Password length: 8",
	}

	parameters := parse_data(data)

	got := calculate_password(parameters)
	want := "edebcaac"

	if want != got {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
