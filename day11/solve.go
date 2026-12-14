package day11

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type (
	Acc         int
	Mutation    func(Acc) Acc
	Condition   func(Acc) bool
	Instruction struct {
		m *Mutation
		c *Condition
	}
)

var (
	conditionRe = regexp.MustCompile(`if acc ([\<\>]) (-?\d*)`)
	mutationRe  = regexp.MustCompile(`(-?\w*) ([+-]) (-?\w*)`)
)

func mustAcc(s string) Acc {
	i, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("Error while trying to convert %s", s)
		panic("Couldn't convert to int")
	}
	return Acc(i)
}

func parseCondition(line string) *Condition {
	var condition Condition
	found := conditionRe.FindStringSubmatch(line)
	if len(found) < 3 {
		return nil
	}

	cmp := found[1]
	value := mustAcc(found[2])

	switch cmp {
	case "<":
		condition = func(acc Acc) bool {
			return acc < value
		}
	case ">":
		condition = func(acc Acc) bool {
			return acc > value
		}
	}

	return &condition
}

func parseMutation(line string) *Mutation {
	var mutation Mutation
	found := mutationRe.FindStringSubmatch(line)
	if len(found) < 4 {
		fmt.Println(line)
		panic("Line doesn't contain mutation")
	}

	leftSide := found[1]
	operator := found[2]
	rightSide := found[3]

	switch operator {
	case "+":
		var addInt Acc
		if leftSide == "acc" {
			addInt = mustAcc(rightSide)
		} else {
			addInt = mustAcc(leftSide)
		}
		mutation = func(acc Acc) Acc {
			return acc + addInt
		}
	case "-":
		if leftSide == "acc" {
			rightSideInt := mustAcc(rightSide)
			mutation = func(acc Acc) Acc {
				return acc - rightSideInt
			}
		} else {
			leftSideInt := mustAcc(leftSide)
			mutation = func(acc Acc) Acc {
				return leftSideInt - acc
			}
		}
	}
	return &mutation
}

func parseInput(input string) []Instruction {
	var instructions []Instruction
	lines := strings.SplitSeq(input, "\n")
	for line := range lines {
		instructions = append(instructions, Instruction{
			m: parseMutation(line),
			c: parseCondition(line),
		})
	}

	return instructions
}

func SolvePuzzle1(input string) int {
	instructions := parseInput(strings.Trim(input, "\n"))

	acc := Acc(2026)
	for _, instruction := range instructions {
		if instruction.c != nil && !(*instruction.c)(acc) {
			continue
		}
		acc = (*instruction.m)(acc)
	}
	return int(acc)
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
