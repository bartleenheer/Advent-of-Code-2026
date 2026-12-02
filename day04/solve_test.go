package day04_test

import (
	"spissable/advent-of-go-template/day04"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day04.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day04.SolvePuzzle2, 2)
}
