package day01

import (
	"sort"
	"strconv"
	"strings"
)

func assembleOccurrenceMap(input string) (occurrence map[int]int, keys []int) {
	lines := strings.Split(input, "\n")
	occurrence = make(map[int]int)

	for _, line := range lines {
		line_int, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		occurrence[line_int]++
	}

	keys = make([]int, 0, len(occurrence))
	for key := range occurrence {
		keys = append(keys, key)
	}
	return
}

func SolvePuzzle1(input string) int {
	occurrence, keys := assembleOccurrenceMap(input)

	sort.SliceStable(keys, func(i, j int) bool {
		return occurrence[keys[i]] > occurrence[keys[j]]
	})

	result := 1
	for _, key := range keys[:3] {
		result *= key
	}

	return result

}

func SolvePuzzle2(input string) int {
	occurrence, keys := assembleOccurrenceMap(input)

	sort.SliceStable(keys, func(i, j int) bool {
		return occurrence[keys[i]] < occurrence[keys[j]]
	})

	result := 1
	for _, key := range keys[:3] {
		result *= key
	}

	return result
}
