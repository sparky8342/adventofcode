package day3

import "testing"

func Test1(t *testing.T) {
	grid := []string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}

	got := squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test2(t *testing.T) {
	grid := []string{
		".#..#",
		".....",
		".....",
		".#..#",
		".....",
	}

	got := squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test3(t *testing.T) {
	grid := []string{
		".....",
		".....",
		".##..",
		".##..",
		".....",
	}

	got := squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test4(t *testing.T) {
	grid := []string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	}

	got := squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test5(t *testing.T) {
	grid := []string{
		"#..#",
		".##.",
		".##.",
		"#..#",
	}

	got := squares(grid)
	want := 2

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test6(t *testing.T) {
	grid := []string{
		"#...#",
		".....",
		"..#.#",
		".....",
		"#.#.#",
	}

	got := squares(grid)
	want := 2

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test7(t *testing.T) {
	grid := []string{
		"#...#..",
		".......",
		"..#...#",
		".......",
		"#...#..",
		".......",
		"..#...#",
	}

	got := squares(grid)
	want := 2

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test8(t *testing.T) {
	grid := []string{
		".##..",
		".##.#",
		".....",
		"#.##.",
		"..##.",
	}

	got := squares(grid)
	want := 2

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test9(t *testing.T) {
	grid := []string{
		"#.#.#",
		".....",
		"#.#.#",
		".....",
		"#.#.#",
	}

	got := squares(grid)
	want := 5

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test10(t *testing.T) {
	grid := []string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	}

	got := squares(grid)
	want := 30

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test11(t *testing.T) {
	grid := []string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}

	got := rotated_squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test12(t *testing.T) {
	grid := []string{
		".#...",
		"....#",
		".....",
		"#....",
		"...#.",
	}

	got := rotated_squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test13(t *testing.T) {
	grid := []string{
		"..#..",
		".....",
		"#...#",
		".....",
		"..#..",
	}

	got := rotated_squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test14(t *testing.T) {
	grid := []string{
		"....#..",
		".......",
		"#......",
		".......",
		"......#",
		".......",
		"..#....",
	}

	got := rotated_squares(grid)
	want := 1

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test15(t *testing.T) {
	grid := []string{
		"#..#..#",
		".......",
		".......",
		"#..#..#",
		".......",
		".......",
		"#..#..#",
	}

	got := rotated_squares(grid)
	want := 6

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test16(t *testing.T) {
	grid := []string{
		"..#....",
		"....#..",
		".#....#",
		"...#...",
		"#....#.",
		"..#....",
		"....#..",
	}

	got := rotated_squares(grid)
	want := 6

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test17(t *testing.T) {
	grid := []string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	}

	got := rotated_squares(grid)
	want := 5

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test18(t *testing.T) {
	grid := []string{
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
	}

	got := rotated_squares(grid)
	want := 196

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
