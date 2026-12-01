package day1

import "testing"

var data = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func Test1(t *testing.T) {
	got := common(data)
	want := 186276

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
