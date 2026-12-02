package utils

import (
	"testing"
)

func RunTests(t *testing.T, solveFunc func(string) int, part int) {
	examples := ReadExamples(t, part)
	for idx, example := range examples {
		example_result := solveFunc(example.Input)
		LogExample(t, idx, example_result, example.Output)
	}

	input := ReadInput(t)
	result := solveFunc(input)
	LogResult(t, result)
}