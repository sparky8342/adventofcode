package day2

import "testing"

func Test1(t *testing.T) {
	program := []byte("obbvb")

	got := move_robot(program)
	want := 16

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test2(t *testing.T) {
	program := []byte("roygbv")

	got := move_robot(program)
	want := 11

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test3(t *testing.T) {
	program := []byte("vbgyor")

	got := move_robot(program)
	want := 30

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test4(t *testing.T) {
	program := []byte("vvvvvv")

	got := move_robot(program)
	want := 35

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test5(t *testing.T) {
	program := []byte("rybryb")

	got := max_move_robot(program)
	want := 32

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test6(t *testing.T) {
	program := []byte("vrvbvg")

	got := max_move_robot(program)
	want := 33

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test7(t *testing.T) {
	program := []byte("groovyyoyo")

	got := max_move_robot(program)
	want := 55

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test8(t *testing.T) {
	program := []byte("roygbvroygbvroygbv")

	got := max_move_robot(program)
	want := 103

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
