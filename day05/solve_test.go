package day05_test

import (
	"spissable/advent-of-go-template/day05"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day05.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day05.SolvePuzzle2, 2)
}
