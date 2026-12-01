package day1

import "testing"

var data = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func Test1(t *testing.T) {
	got, _ := common(data)
	want := 186276

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func Test2(t *testing.T) {
	_, got := common(data)
	want := 193050

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
