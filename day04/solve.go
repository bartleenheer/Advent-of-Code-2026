package day04

import (
	"fmt"
	"regexp"
	"strings"
)

const OPTIONS = "roygbv"

func isThePattern(line, pattern string) bool {
	patternLength := len(pattern)
	if patternLength <= 0 {
		return false
	}
	for i, patternChar := range pattern {
		foundLineChar := ""
		for j := i; j < len(line); j += patternLength {
			lineChar := line[j]
			if lineChar == '?' {
				continue
			}

			if (patternChar != '?' && rune(lineChar) != patternChar) || (foundLineChar != "" && string(line[j]) != foundLineChar) {
				return false
			}

			if patternChar == '?' && foundLineChar == "" {
				foundLineChar = string(lineChar)
			}

		}
	}
	return true
}

func determineNextPatternPiece(line, pattern string) string {
	if isThePattern(line, pattern) {
		return pattern
	}
	lineLength := len(line)
	currentPatternLength := len(pattern)
	if lineLength == currentPatternLength {
		return ""
	}

	currentChar := line[currentPatternLength]
	if currentChar != '?' {
		return determineNextPatternPiece(line, pattern+string(currentChar))
	}
	var shortestPattern string
	for _, option := range OPTIONS {
		foundPattern := determineNextPatternPiece(line, pattern+fmt.Sprintf("%c", option))
		if foundPattern != "" && (shortestPattern == "" || len(foundPattern) < len(shortestPattern)) {
			shortestPattern = foundPattern
		}
	}
	return shortestPattern
}

func determineShortestPatternWithQuestionMarks(line, pattern string) string {
	if isThePattern(line, pattern) {
		return pattern
	}
	lineLength := len(line)
	currentPatternLength := len(pattern)
	if lineLength == currentPatternLength {
		return pattern
	}

	currentChar := line[currentPatternLength]
	return determineShortestPatternWithQuestionMarks(line, pattern+string(currentChar))
}

func SolvePuzzle1(input string) int {
	lines := strings.Split(input, "\n")
	output := 0
	for _, line := range lines {
		output += len(determineShortestPatternWithQuestionMarks(line, ""))
	}
	return output
}

func SolvePuzzle2(input string) int {
	re, err := regexp.Compile("\n")
	if err != nil {
		fmt.Println("Error compiling regex:", err)
		panic("Regex issue")
	}
	line := re.ReplaceAllString(input, "")
	return len(determineShortestPatternWithQuestionMarks(line, ""))
}
