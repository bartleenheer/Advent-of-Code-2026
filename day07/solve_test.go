package day07_test

import (
	"spissable/advent-of-go-template/day07"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	utils.RunTests(t, day07.SolvePuzzle1, 1)
}

func TestSolvePuzzle2(t *testing.T) {
	utils.RunTests(t, day07.SolvePuzzle2, 2)
}
