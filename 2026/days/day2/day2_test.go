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
