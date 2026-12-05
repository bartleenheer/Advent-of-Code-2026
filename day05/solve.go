package day05

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	permute "github.com/etnz/permute"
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
		// fmt.Printf("Single digit %s\n", command)
		if display == "0" {
			return command
		}
		return display + command
	}
	// Multiplication
	if matchPattern("\\*\\d", command) {
		// fmt.Printf("Multiply %s\n", command)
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
		// fmt.Printf("Divide %s\n", command)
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
		// fmt.Printf("Replace %s\n", command)
		old := string(command[0])
		new := string(command[3])
		return strings.Replace(display, old, new, -1)
	}
	if matchPattern("^oct", command) {
		// fmt.Printf("oct %s\n", command)
		displayInteger, err := strconv.Atoi(display)
		if err != nil {
			fmt.Printf("Something went wrong converting %s to int\n", display)
		}
		return fmt.Sprintf("%o", displayInteger)
	}
	if matchPattern("^bksp", command) {
		// fmt.Printf("bksp %s\n", command)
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

func parseInput(line string, repeat int) []string {
	result := []string{}
	splitLine := strings.Split(line, " ")
	for _, command := range splitLine {
		trimmedCommand := strings.Trim(command, "[]")
		for range repeat {
			result = append(result, trimmedCommand)
		}
	}
	return result
}

func generateCombinationsOfInput(commands []string, maxLength int) [][]string {
	var result [][]string
	for i := 1; i <= maxLength; i++ {
		combinations := permute.Combinations(i, commands)
		for comb := range combinations {
			combPermutations := permute.Permutations(comb)
			for _, permutation := range combPermutations {
				permCopy := make([]string, len(permutation))
				copy(permCopy, permutation)
				result = append(result, permCopy)
				// fmt.Printf("Perm: %s, permCopy: %s, Result: %s\n", permutation, permCopy, result)

			}
			// fmt.Printf("Comb: %s, Result: %s\n", comb, result)
		}
	}
	return result
}

func executeCommandSet(commandSet []string) int {
	display := "0"
	for _, command := range commandSet {
		display = executeCommand(display, command)
	}
	result, err := strconv.Atoi(display)
	if err != nil {
		fmt.Printf("Couldn't convert result to int, %s\n", display)
	}
	return result
}

func SolvePuzzle1(input string) int {
	availableCommands := parseInput(input, 3)
	allCombinations := generateCombinationsOfInput(availableCommands, 3)
	resultMap := make(map[int][]string)
	result := 0
	for _, combination := range allCombinations {
		result := executeCommandSet(combination)
		resultMap[result] = combination
	}
	for key := range resultMap {
		result += int(key)
	}
	return result
}

type ResultsMap = map[int]bool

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
	availableCommands := parseInput(input, 1)
	resultsMap := make(ResultsMap)
	resultsMap[0] = true

	tryCommands("0", &availableCommands, &resultsMap)

	result := 0
	for key := range resultsMap {
		result += key
	}
	return result
}
