package day9

import "testing"

func Test1(t *testing.T) {
	data := []string{
		"...#..",
		"......",
		"F...F.",
		"L..7..",
		"......",
		"...#..",
	}

	got := fix_board(data)
	want := 290521

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test2(t *testing.T) {
	data := []string{
		"F-7",
		"|#|",
		"L-J",
	}

	got := fix_board(data)
	want := 50104

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test3(t *testing.T) {
	data := []string{
		"..........",
		".|.F..|...",
		"..|....-..",
		"...L.F-..J",
		"L...#...-.",
		".....-...|",
		"..7#L..|..",
		"|.........",
		"..||..-.-.",
		"..........",
	}

	got := fix_board(data)
	want := 1853455

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
