package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type Examples []struct {
	Input  string
	Output int
}

func ReadInput(t *testing.T) string {
	_, file, _, ok := runtime.Caller(2)
	if !ok {
		t.Fatal("Failed to get caller information. Can't determine which day to load.")
	}

	filePath := fmt.Sprintf("%s/input.txt", filepath.Dir(file))
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal("Input file not found. Make sure to run `make init` to complete the one-time setup.")
	}

	return string(bytes.TrimSpace(content))
}

func ReadExamples(t *testing.T, part int) Examples {
	_, file, _, ok := runtime.Caller(2)
	if !ok {
		t.Fatal("Failed to get caller information. Can't determine which day to load.")
	}

	filePath := fmt.Sprintf("%s/part%d_example.json", filepath.Dir(file), part)

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("part%d_example.json file not found. Make sure to run `make init` to complete the one-time setup.", part)
	}

	if len(string(bytes.TrimSpace(content))) == 0 {
		t.Logf("part%d_example.json empty, add the examples in format [{\"input\": \"example_input\", \"output\": 0},...].", part)
	}

	var examples Examples

	err = json.Unmarshal([]byte(content), &examples)

	if err != nil {
		t.Fatalf("part%d_example.json couldn't be parsed, add the examples in format [{\"input\": \"example_input\", \"output\": 0},...].", part)
	}

	for _, example := range examples {
		example.Input = strings.Trim(example.Input, "\n")
	}

	return examples
}
