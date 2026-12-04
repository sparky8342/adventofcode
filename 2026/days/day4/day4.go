package day4

import (
	"fmt"
	"loader"
	"strings"
)

func is_repeating_subseq(barcode string, seq string) bool {
	wildcards := make([]byte, len(seq))
	for i := range wildcards {
		wildcards[i] = '?'
	}

	for i := 0; i < len(barcode); i += len(seq) {
		for j := 0; j < len(seq); j++ {
			if i+j == len(barcode) {
				return true
			}
			if barcode[i+j] == '?' {
				continue
			}
			if seq[j] == '?' {
				if wildcards[j] == '?' {
					wildcards[j] = barcode[i+j]
				} else if wildcards[j] != barcode[i+j] {
					return false
				}
				continue
			}
			if barcode[i+j] != seq[j] {
				return false
			}
		}
	}
	return true
}

func ins(barcode string) int {
	// all question marks
	if strings.Count(barcode, "?") == len(barcode) {
		return 1
	}

	for i := 1; i <= len(barcode); i++ {
		if is_repeating_subseq(barcode, barcode[0:i]) {
			return i
		}
	}

	return -1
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

	str := strings.Replace(strings.Join(data, ""), "\n", "", -1)
	part2 := instructions_needed([]string{str})

	fmt.Printf("%d %d\n", part1, part2)
}
