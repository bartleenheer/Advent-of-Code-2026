package utils

import (
	"fmt"
	"testing"
	"time"
)

func timer(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took %v\n", name, time.Since(start))
	}
}

func timeSolveFunc(solveFunc func(string) int, input string, name string) int {
	defer timer(name)()
	return solveFunc(input)
}

func RunTests(t *testing.T, solveFunc func(string) int, part int) {
	examples := ReadExamples(t, part)
	for idx, example := range examples {
		example_result := timeSolveFunc(solveFunc, example.Input, fmt.Sprintf("Example %d", idx))
		LogExample(t, idx, example_result, example.Output)
	}

	input := ReadInput(t)
	result := timeSolveFunc(solveFunc, input, "Puzzle input")
	LogResult(t, result)
}
