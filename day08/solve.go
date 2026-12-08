package day08

import (
	"fmt"
	"regexp"
	"strconv"
)

type Puzzle struct {
	seed   string
	start  int
	length int
}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func parseInput(input string) Puzzle {
	re := regexp.MustCompile(`Seed: (\w*)\nPassword start: (\d*)\nPassword length: (\d*)`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 4 {
		panic("Couldn't parse input")
	}
	seed := matches[1]
	start, err := strconv.Atoi(matches[2])
	if err != nil {
		panic("Something went wrong converting start to int")
	}
	length, err := strconv.Atoi(matches[3])
	if err != nil {
		panic("Something went wrong converting length to int")
	}
	return Puzzle{seed, start, length}
}

func (puzzle *Puzzle) extendSeedTimes(times int) {
	for current := range times {
		substring := Reverse((*puzzle).seed[current : current*2+1])
		(*puzzle).seed += substring
	}
}

func (puzzle *Puzzle) extendSeed(until int) {
	current := 0
	for len((*puzzle).seed) < until {
		substring := Reverse((*puzzle).seed[current : current*2+1])
		(*puzzle).seed += substring
		current++
	}
}

func (puzzle *Puzzle) getPass() string {
	return puzzle.seed[puzzle.start-1 : puzzle.start+puzzle.length-1]
}

func SolvePuzzle1(input string) int {
	puzzle := parseInput(input)
	puzzle.extendSeed(puzzle.start + puzzle.length)
	fmt.Println(puzzle.getPass())
	return 0
}

func SolvePuzzle2(input string) int {
	puzzle := parseInput(input)
	puzzle.start += 100000000000000
	i, extendLength := puzzle.determineMinimumLengtheningNeeded()
	endIndex := i + extendLength - puzzle.start
	puzzle.extendSeed(endIndex)
	fmt.Println(Reverse(puzzle.seed[endIndex-puzzle.length : endIndex]))
	return 0
}

func (puzzle *Puzzle) determineMinimumLengtheningNeeded() (i, length int) {
	runningLength := len(puzzle.seed)
	for runningLength < puzzle.start+puzzle.length {
		i++
		runningLength += i
	}

	return i, runningLength
}
