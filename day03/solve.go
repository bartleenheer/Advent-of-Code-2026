package day03

import (
	"strings"
)

type Grid [][]rune

type coords struct {
	X int
	Y int
}

type Dir int64

const (
	UP    Dir = 0
	RIGHT Dir = 1
	DOWN  Dir = 2
	LEFT  Dir = 3

	TREE   rune = rune('#')
	GROUND rune = rune('.')
)

func (grid *Grid) stepIsLegal(startPoint coords, step coords) bool {
	if startPoint.Y+step.Y < 0 || startPoint.Y+step.Y >= len(*grid) {
		return false
	}

	if startPoint.X+step.X < 0 || startPoint.X+step.X >= len((*grid)[0]) {
		return false
	}

	return true
}

func (grid *Grid) nextSquareCornerPlus(startPoint coords, direction Dir, steps coords) int {
	switch direction {
	case RIGHT:
		if startPoint.Y >= len(*grid) {
			return 0
		}
		remainingLines := (*grid)[startPoint.Y:]

		total := 0
		for internal_y, fullLine := range remainingLines {
			y := internal_y + startPoint.Y
			remainingLine := fullLine[startPoint.X+1:]
			for internal_x, cell := range remainingLine {
				x := internal_x + startPoint.X + 1
				if cell == TREE {
					total += grid.nextSquareCornerPlus(coords{x, y}, DOWN, coords{-internal_y, internal_x + 1})
				}
			}
		}
		return total
	case DOWN:
		if !grid.stepIsLegal(startPoint, steps) {
			return 0
		}
		cell := (*grid)[startPoint.Y+steps.Y][startPoint.X+steps.X]
		if cell != TREE {
			return 0
		}
		return grid.nextSquareCornerPlus(coords{startPoint.X + steps.X, startPoint.Y + steps.Y}, LEFT, coords{-steps.Y, steps.X})
	case LEFT:
		if !grid.stepIsLegal(startPoint, steps) {
			return 0
		}
		cell := (*grid)[startPoint.Y+steps.Y][startPoint.X+steps.X]
		if cell != TREE {
			return 0
		}
		return 1
	}

	panic("Function should have returned")
}

func (grid *Grid) nextSquareCorner(startPoint coords, direction Dir, steps int) int {
	switch direction {
	case RIGHT:
		if startPoint.Y >= len(*grid) {
			return 0
		}
		remainingLine := (*grid)[startPoint.Y][startPoint.X+1:]
		total := 0
		for internal_x, cell := range remainingLine {
			x := internal_x + startPoint.X + 1
			if cell == TREE {
				total += grid.nextSquareCorner(coords{x, startPoint.Y}, DOWN, x-startPoint.X)
			}
		}
		return total
	case DOWN:
		if startPoint.Y+steps >= len(*grid) {
			return 0
		}
		if steps == 0 {
			panic("Steps should be at least 1 in this case")
		}
		cell := (*grid)[startPoint.Y+steps][startPoint.X]
		if cell != TREE {
			return 0
		}
		return grid.nextSquareCorner(coords{startPoint.X, startPoint.Y + steps}, LEFT, steps)
	case LEFT:
		if startPoint.X-steps < 0 {
			return 0
		}
		if steps == 0 {
			panic("Steps should be at least 1 in this case")
		}
		cell := (*grid)[startPoint.Y][startPoint.X-steps]
		if cell != TREE {
			return 0
		}
		return 1
	}
	panic("Function should have returned")
}

func (grid *Grid) numberOfValidSquaresPlus() int {
	total := 0
	for y, line := range (*grid)[:len(*grid)-1] {
		for x, cell := range line {
			if cell == TREE {
				total += grid.nextSquareCornerPlus(coords{x, y}, RIGHT, coords{0, 0})
			}
		}
	}
	return total
}

func (grid *Grid) numberOfValidSquares() int {
	total := 0
	for y, line := range (*grid)[:len(*grid)-1] {
		for x, cell := range line {
			if cell == TREE {
				total += grid.nextSquareCorner(coords{x, y}, RIGHT, 0)
			}
		}
	}
	return total
}

func SolvePuzzle1(input string) int {
	lines := strings.Split(strings.Trim(input, "\n"), "\n")
	grid := make(Grid, len(lines))
	for y, line := range lines {
		cells := strings.Split(line, "")
		grid[y] = make([]rune, len(cells))
		for x, cell := range cells {
			if len(cell) != 1 {
				panic("Length should be 1")
			}
			grid[y][x] = rune(cell[0])
		}
	}
	result := grid.numberOfValidSquares()
	println(result)
	return result
}

func SolvePuzzle2(input string) int {
	lines := strings.Split(strings.Trim(input, "\n"), "\n")
	grid := make(Grid, len(lines))
	for y, line := range lines {
		cells := strings.Split(line, "")
		grid[y] = make([]rune, len(cells))
		for x, cell := range cells {
			if len(cell) != 1 {
				panic("Length should be 1")
			}
			grid[y][x] = rune(cell[0])
		}
	}
	result := grid.numberOfValidSquaresPlus()
	println(result)
	return result
}
