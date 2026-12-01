package day1

import (
	"fmt"
	"loader"
	"sort"
)

func common(ids []int) (int, int) {
	seen := map[int]int{}
	for _, id := range ids {
		seen[id]++
	}

	ids = []int{}
	for key := range seen {
		ids = append(ids, key)
	}

	sort.Slice(ids, func(i, j int) bool {
		return seen[ids[i]] > seen[ids[j]]
	})

	l := len(ids)
	return ids[0] * ids[1] * ids[2], ids[l-1] * ids[l-2] * ids[l-3]
}

func Run() {
	loader.Day = 1
	data := loader.GetInts()
	part1, part2 := common(data)

	fmt.Printf("%d %d\n", part1, part2)
}
