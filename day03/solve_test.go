package day03_test

import (
	"spissable/advent-of-go-template/day03"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day03.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day03.SolvePuzzle2, 2)
}
