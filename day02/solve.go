package day02

import (
	"strings"
)

func Reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

type progress struct {
	loop int;
	current int;
	pattern string;
}

func (p *progress) indexOfChar(char string) int {
	return strings.Index(p.pattern, char)
}

func (p *progress) progressToNextChar(char string) {
	patternIndex := p.indexOfChar(char)
	if (patternIndex <= p.current) {
		p.loop++
	}
	p.current = patternIndex
}

func (p *progress) calculateTotalDistance() int {
	patternLength := len(p.pattern)
	return p.loop * patternLength + p.current
}

func (p *progress) determineFurthestInstructionOrder() string {
	runes := []rune(p.pattern)
	currentChar := runes[p.current]
	reversedPattern := Reverse(p.pattern)
	idx := strings.Index(reversedPattern, string(currentChar))
	return reversedPattern[idx:] + reversedPattern[:idx]
}

func SolvePuzzle1(input string) int {
	p := progress{
		0,
		0,
		"roygbv",
	}

	instructions := strings.SplitSeq(input, "")

	for instruction := range instructions {
		p.progressToNextChar(instruction)
	}

	return p.calculateTotalDistance()
}

func SolvePuzzle2(input string) int {
	p := progress{
		0,
		0,
		"roygbv",
	}

	instructions := strings.SplitSeq(input, "")

	instructionMap := make(map[string]int)
	totalLength := 0
	for instruction := range instructions {
		instructionMap[instruction]++
		totalLength++
	}

	for i := 0; i < totalLength; i++ {
		order := []rune(p.determineFurthestInstructionOrder())
		for _, attempt := range order {
			attemptStr := string(attempt)
			if instructionMap[attemptStr] > 0 {
				instructionMap[attemptStr]--
				p.progressToNextChar(attemptStr)
				break
			}
		}
	}	

	return p.calculateTotalDistance()
}
