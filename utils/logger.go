package utils

import "testing"

func LogExample(t *testing.T, example, result, expected int) {
	if (result == expected) {
		t.Logf("Example %d successful! Output: %d\n", example, result)
	} else {
		t.Fatalf("Example %d failed! Output: %d, Expected: %d\n", example, result, expected)
	}
}

func LogResult(t *testing.T, result int) {
	t.Logf("Result: \x1b[34m%d\x1b[0m", result)
}
