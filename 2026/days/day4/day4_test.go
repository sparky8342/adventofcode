package day4

import "testing"

var data = []string{
	"rgbrgbrgbr",
	"?rv",
	"o??v???y",
	"??bg?v??",
	"??b?????",
	"???",
}

func Test1(t *testing.T) {
	got := instructions_needed(data)
	want := 16

	if want != got {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
