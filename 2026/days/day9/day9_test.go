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

	grid := parse_data(data)

	grid = fix_board(grid)
	got := grid_time(grid)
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

	grid := parse_data(data)

	grid = fix_board(grid)
	got := grid_time(grid)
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

	grid := parse_data(data)

	grid = fix_board(grid)
	got := grid_time(grid)
	want := 1853455

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test4(t *testing.T) {
	data := []string{
		"F-7#F7",
		"L.....",
		"F..JF.",
		"L..7..",
		"F.....",
		"L-J#LJ",
	}

	grid := parse_data(data)

	grid = fill_board(fix_board(grid))
	got := grid_time(grid)
	want := 662985

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test5(t *testing.T) {
	data := []string{
		"F7F-.....7",
		"|||F..|L..",
		"..||FJL-..",
		"...LJF-..J",
		"L..7#L..-7",
		"F..JF-.F7|",
		"|F7#L..|||",
		"|||F...JLJ",
		"||||..---7",
		"LJLJL----J",
	}

	grid := parse_data(data)

	grid = fill_board(fix_board(grid))
	got := grid_time(grid)
	want := 2663193

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
