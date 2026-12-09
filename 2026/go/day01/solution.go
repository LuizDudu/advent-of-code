package day01

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var Input string

func main() {
	part1 := Part1(Input)
	fmt.Println("Part1:", part1)
}

func Part1(input string) int {
	kv := map[string]int{}
	ids := strings.Split(strings.TrimSpace(input), "\n")

	for _, id := range ids {
		val, exists := kv[id]
		if !exists {
			kv[id] = 1
			continue
		}

		kv[id] = val + 1
	}

	sortedIdsAsStrings := slices.SortedFunc(maps.Keys(kv), func(a, b string) int {
		return cmp.Compare(kv[b], kv[a])
	})

	sorted := make([]int, 0, len(sortedIdsAsStrings))
	for _, idAsString := range sortedIdsAsStrings {
		id, err := strconv.Atoi(idAsString)
		if err != nil {
			panic(err)
		}

		sorted = append(sorted, id)
	}

	return sorted[0] * sorted[1] * sorted[2]
}

func Part2(input string) int {
	kv := map[string]int{}
	ids := strings.Split(strings.TrimSpace(input), "\n")

	for _, id := range ids {
		val, exists := kv[id]
		if !exists {
			kv[id] = 1
			continue
		}

		kv[id] = val + 1
	}

	sortedIdsAsStrings := slices.SortedFunc(maps.Keys(kv), func(a, b string) int {
		return cmp.Compare(kv[b], kv[a])
	})

	sorted := make([]int, 0, len(sortedIdsAsStrings))
	for _, idAsString := range sortedIdsAsStrings {
		id, err := strconv.Atoi(idAsString)
		if err != nil {
			panic(err)
		}

		sorted = append(sorted, id)
	}

	lastItemIndex := len(sorted) - 1
	return sorted[lastItemIndex] * sorted[lastItemIndex-1] * sorted[lastItemIndex-2]
}
