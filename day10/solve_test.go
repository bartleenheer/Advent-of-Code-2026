package day10_test

import (
	"spissable/advent-of-go-template/day10"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day10.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day10.SolvePuzzle2, 2)
}
