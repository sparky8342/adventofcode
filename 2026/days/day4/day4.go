package day4

import (
	"fmt"
	"loader"
	"strings"
)

var colours []byte

func init() {
	colours = []byte("roygbv")
}

func is_repeating_subseq(barcode string, seq []byte) bool {
	for i := 0; i < len(barcode); i += len(seq) {
		for j := 0; j < len(seq); j++ {
			if i+j == len(barcode) {
				return true
			}
			if barcode[i+j] == '?' {
				continue
			}
			if barcode[i+j] != seq[j] {
				return false
			}
		}
	}
	return true
}

func dfs(barcode string, seq []byte, smallest *int) {
	if len(seq) > *smallest {
		return
	}

	if is_repeating_subseq(barcode, seq) {
		if len(seq) < *smallest {
			*smallest = len(seq)
		}
		return
	}

	if len(seq) == len(barcode) {
		return
	}

	if barcode[len(seq)] == '?' {
		for _, colour := range colours {
			dfs(barcode, append(seq, colour), smallest)
		}
	} else {
		dfs(barcode, append(seq, barcode[len(seq)]), smallest)
	}
}

func ins(barcode string) int {
	// no question marks
	if !strings.Contains(barcode, "?") {
		for l := 1; l <= len(barcode); l++ {
			if is_repeating_subseq(barcode, []byte(barcode[0:l])) {
				return l
			}
		}
	}

	// all question marks
	if strings.Count(barcode, "?") == len(barcode) {
		return 1
	}

	smallest := 9999
	if barcode[0] == '?' {
		for _, colour := range colours {
			dfs(barcode, []byte{colour}, &smallest)
		}
	} else {
		dfs(barcode, []byte{barcode[0]}, &smallest)
	}

	return smallest
}

func instructions_needed(data []string) int {
	total := 0
	for _, barcode := range data {
		total += ins(barcode)
	}
	return total
}

func Run() {
	loader.Day = 4
	data := loader.GetStrings()
	part1 := instructions_needed(data)

	fmt.Printf("%d %d\n", part1, -1)
}
