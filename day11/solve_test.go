package day11_test

import (
	"testing"

	"spissable/advent-of-go-template/day11"
	"spissable/advent-of-go-template/utils"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day11.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day11.SolvePuzzle2, 2)
}
