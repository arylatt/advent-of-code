package aoc202601

import (
	"slices"
	"strconv"

	"github.com/arylatt/advent-of-code/elves"
)

func buildTransposedMap(input string) (map[int][]int, []int) {
	lines := elves.SplitIntoLines(input)

	idMap := map[int]int{}
	maxCount := 0

	for _, line := range lines {
		id := elves.Atoi(line)

		if _, ok := idMap[id]; !ok {
			idMap[id] = 0
		}

		idMap[id]++

		if idMap[id] > maxCount {
			maxCount = idMap[id]
		}
	}

	transposed := map[int][]int{}
	counts := []int{}

	for id, count := range idMap {
		if _, ok := transposed[count]; !ok {
			transposed[count] = []int{}
			counts = append(counts, count)
		}

		transposed[count] = append(transposed[count], id)
	}

	return transposed, counts
}

func Part1(input string) (output string) {
	transposed, counts := buildTransposedMap(input)

	slices.Sort(counts)
	slices.Reverse(counts)

	result := 1

	for i := 0; i < 3; i++ {
		for j, id := range transposed[counts[i]] {
			if i >= 3 {
				break
			}

			result *= id

			if j != 0 {
				i++
			}
		}
	}

	return strconv.Itoa(result)
}

func Part2(input string) (output string) {
	transposed, counts := buildTransposedMap(input)

	slices.Sort(counts)

	result := 1
	idx := 0

	for i := 0; i < 3; i++ {
		for j, id := range transposed[counts[idx]] {
			if i >= 3 {
				break
			}

			result *= id

			if j != 0 {
				i++
			}
		}

		idx++
	}

	return strconv.Itoa(result)
}
