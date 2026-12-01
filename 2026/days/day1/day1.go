package day1

import (
	"fmt"
	"loader"
	"sort"
)

func common(ids []int) int {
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
	return ids[0] * ids[1] * ids[2]
}

func Run() {
	loader.Day = 1
	data := loader.GetInts()
	part1 := common(data)

	fmt.Printf("%d %d\n", part1, -1)
}
