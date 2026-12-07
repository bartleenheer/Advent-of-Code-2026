package day07

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Coordinate struct {
	X int
	Y int
}

type CoordinateMap = map[string]Coordinate
type InstructionMap = map[string]string

func parseInput(input string) InstructionMap {
	lines := strings.SplitSeq(input, "\n")
	re := regexp.MustCompile(`^(\w*) is (.*)`)

	instructionMap := make(InstructionMap)

	for line := range lines {
		match := re.FindStringSubmatch(line)
		if len(match) < 3 {
			continue
		}
		instructionMap[match[1]] = match[2]
	}
	return instructionMap
}

func parseInt(input string) int {
	x, err := strconv.Atoi(input)
	if err != nil {
		fmt.Printf("Couln't convert %s", input)
		panic("")
	}
	return x
}

func (start Coordinate) findMiddle(end Coordinate) Coordinate {
	diff := Coordinate{(start.X - end.X) / 2, (start.Y - end.Y) / 2}
	return end.move(diff.X, diff.Y)
}

func (start Coordinate) move(dx, dy int) Coordinate {
	return Coordinate{start.X + dx, start.Y + dy}
}

func solveInstruction(node string, instructionMap *InstructionMap, knownPoints *CoordinateMap) Coordinate {
	if _, exists := (*knownPoints)[node]; exists {
		return (*knownPoints)[node]
	}

	if _, exists := (*instructionMap)[node]; !exists {
		fmt.Println(node)
		panic("Node not in instructionMap")
	}

	instruction := (*instructionMap)[node]

	if matchedIsAt := regexp.MustCompile(`^at (\d*),(\d*)`).FindStringSubmatch(instruction); len(matchedIsAt) == 3 {
		x := parseInt(matchedIsAt[1])
		y := parseInt(matchedIsAt[2])
		coordinate := Coordinate{x, y}
		(*knownPoints)[node] = coordinate
		return coordinate
	}

	if matchedIsFrom := regexp.MustCompile(`^([+-]\d*),([+-]\d*) from (\w*)`).FindStringSubmatch(instruction); len(matchedIsFrom) == 4 {
		dx := parseInt(matchedIsFrom[1])
		dy := parseInt(matchedIsFrom[2])
		otherNode := matchedIsFrom[3]
		otherNodeCoord := solveInstruction(otherNode, instructionMap, knownPoints)

		coordinate := otherNodeCoord.move(dx, dy)
		(*knownPoints)[node] = coordinate
		return coordinate
	}

	if matchedIsBetween := regexp.MustCompile(`^between (\w*) and (\w*)`).FindStringSubmatch(instruction); len(matchedIsBetween) == 3 {
		startNode := matchedIsBetween[1]
		startNodeCoord := solveInstruction(startNode, instructionMap, knownPoints)
		endNode := matchedIsBetween[2]
		endNodeCoord := solveInstruction(endNode, instructionMap, knownPoints)

		coordinate := startNodeCoord.findMiddle(endNodeCoord)
		(*knownPoints)[node] = coordinate
		return coordinate
	}

	panic("Instruction not recognized")
}

func SolvePuzzle1(input string) int {
	instructionMap := parseInput(input)
	knownPoints := make(CoordinateMap)
	fmt.Println(solveInstruction("SHOVEL", &instructionMap, &knownPoints))
	return 0
}

func SolvePuzzle2(input string) int {
	instructionMap := parseInput(input)
	knownPoints := make(CoordinateMap)
	// fmt.Println(solveInstruction("GDKSGJ", &instructionMap, &knownPoints))
	// fmt.Println(solveInstruction("D", &instructionMap, &knownPoints))
	return 0
}
