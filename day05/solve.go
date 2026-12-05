package day05

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func matchPattern(pattern, input string) bool {
	regexPattern, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	matched := regexPattern.MatchString(input)
	return matched
}

func executeCommand(display, command string) string {
	// Single digit
	if matchPattern("^\\d$", command) {
		if display == "0" {
			return command
		}
		return display + command
	}
	// Multiplication
	if matchPattern("\\*\\d", command) {
		displayInteger, err := strconv.Atoi(display)
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", display)
		}
		commandInteger, err := strconv.Atoi(command[1:])
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", command)
		}
		return fmt.Sprintf("%d", displayInteger*commandInteger)
	}
	if matchPattern("^/\\d", command) {
		displayInteger, err := strconv.Atoi(display)
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", display)
		}
		commandInteger, err := strconv.Atoi(command[1:])
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", command)
		}
		return fmt.Sprintf("%d", int(math.Floor(float64(displayInteger)/float64(commandInteger))))
	}
	if matchPattern("^\\d->\\d", command) {
		old := string(command[0])
		new := string(command[3])
		return strings.ReplaceAll(display, old, new)
	}
	if matchPattern("^oct", command) {
		displayInteger, err := strconv.Atoi(display)
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", display)
		}
		return fmt.Sprintf("%o", displayInteger)
	}
	if matchPattern("^bksp", command) {
		if display == "0" {
			return display
		}
		if len(display) == 1 {
			return "0"
		}
		return display[:len(display)-1]
	}
	panic("Wrong input")
}

func parseInput(line string) []string {
	result := []string{}
	splitLine := strings.SplitSeq(line, " ")
	for command := range splitLine {
		result = append(result, strings.Trim(command, "[]"))
	}
	return result
}

func tryCommandsUntilThree(display string, availableCommands *[]string, resultsMap *ResultsMap, depth int) {
	if depth >= 3 {
		return
	}
	for _, command := range *availableCommands {
		resultString := executeCommand(display, command)
		result, err := strconv.Atoi(resultString)
		if err != nil {
			panic("HELP")
		}
		(*resultsMap)[result] = true
		tryCommandsUntilThree(resultString, availableCommands, resultsMap, depth+1)
	}
}

type ResultsMap = map[int]bool

func SolvePuzzle1(input string) int {
	availableCommands := parseInput(input)
	resultsMap := make(ResultsMap)
	resultsMap[0] = true

	tryCommandsUntilThree("0", &availableCommands, &resultsMap, 0)

	result := 0
	for key := range resultsMap {
		result += key
	}
	return result
}

func tryCommands(display string, availableCommands *[]string, resultsMap *ResultsMap) {
	for _, command := range *availableCommands {
		resultString := executeCommand(display, command)
		result, err := strconv.Atoi(resultString)
		if err != nil {
			panic("HELP")
		}
		if !(*resultsMap)[result] && result < 10000 {
			(*resultsMap)[result] = true
			tryCommands(resultString, availableCommands, resultsMap)
		}
	}
}

func SolvePuzzle2(input string) int {
	availableCommands := parseInput(input)
	resultsMap := make(ResultsMap)
	resultsMap[0] = true

	tryCommands("0", &availableCommands, &resultsMap)

	result := 0
	for key := range resultsMap {
		result += key
	}
	return result
}
