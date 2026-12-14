package day12

import (
	"fmt"
	"regexp"
	"strings"
)

type (
	Grid [][]rune
	Dir  byte
	Room struct {
		recursive    Grid
		mundane      Grid
		mundanePaths MundanePaths
	}
	Rooms        map[rune]*Room
	WaysOut      map[Dir]int
	MundanePaths map[Dir]WaysOut
	Coordinate   struct {
		x int
		y int
	}
	Visited map[Coordinate]bool
)

const (
	Wall  rune = '#'
	Empty rune = '.'

	LEFT   Dir = 0
	TOP    Dir = 1
	RIGHT  Dir = 2
	BOTTOM Dir = 3
)

var (
	puzzleRe   = regexp.MustCompile(`Room "(\w)":\n\n((\w+\n)+)\n(([#.]+\n)+)`)
	Directions = []Dir{LEFT, TOP, RIGHT, BOTTOM}
)

func (g *Grid) coordinatesFromDirection(start Coordinate, dir Dir) *Coordinate {
	gridSize := len(*g)
	switch dir {
	case LEFT:
		if start.x <= 0 {
			return nil
		}
		return &Coordinate{start.x - 1, start.y}
	case TOP:
		if start.y <= 0 {
			return nil
		}
		return &Coordinate{start.x, start.y - 1}
	case RIGHT:
		if start.x >= gridSize-1 {
			return nil
		}
		return &Coordinate{start.x + 1, start.y}
	case BOTTOM:
		if start.y >= gridSize-1 {
			return nil
		}
		return &Coordinate{start.x, start.y + 1}
	}
	panic("Invalid direction")
}

func (g *Grid) atCoordinate(c Coordinate) rune {
	return (*g)[c.y][c.x]
}

func (g *Grid) atExit(c Coordinate) (bool, Dir) {
	if c.x == 0 {
		return true, LEFT
	}
	if c.y == 0 {
		return true, TOP
	}
	gridSize := len(*g)
	if c.y == gridSize-1 {
		return true, BOTTOM
	}
	if c.x == gridSize-1 {
		return true, RIGHT
	}
	return false, LEFT
}

func (g *Grid) getEntranceCoordinate(dir Dir) Coordinate {
	gridSize := len(*g)
	halfway := (gridSize - 1) / 2
	switch dir {
	case LEFT:
		return Coordinate{0, halfway}
	case TOP:
		return Coordinate{halfway, 0}
	case RIGHT:
		return Coordinate{gridSize - 1, halfway}
	case BOTTOM:
		return Coordinate{halfway, gridSize - 1}
	}
	panic("Invalid direction")
}

func (g *Grid) findWaysOut(current Coordinate, visited *Visited, step int, firstStep bool, waysOut *WaysOut) {
	if (*visited)[current] {
		return
	}
	(*visited)[current] = true
	if g.atCoordinate(current) == Wall {
		return
	}
	if !firstStep {
		if atExit, exit := g.atExit(current); atExit {
			if currentSteps := (*waysOut)[exit]; currentSteps == 0 || currentSteps > step {
				(*waysOut)[exit] = step
				return
			}
		}
	}
	for _, dir := range Directions {
		next := g.coordinatesFromDirection(current, dir)
		if next == nil {
			continue
		}

		g.findWaysOut(*next, visited, step+1, false, waysOut)
	}
}

func (g *Grid) determineMundanePaths() MundanePaths {
	mundanePaths := make(MundanePaths)
	for _, entry := range Directions {
		visited := make(Visited)
		waysOut := make(WaysOut)
		start := g.getEntranceCoordinate(entry)
		g.findWaysOut(start, &visited, 1, true, &waysOut)
		mundanePaths[entry] = waysOut
	}
	return mundanePaths
}

func parseGrid(input string) Grid {
	var output [][]rune
	lines := strings.SplitSeq(strings.Trim(input, "\n"), "\n")
	for line := range lines {
		output = append(output, []rune(line))
	}
	return output
}

func parseInput(input string) Rooms {
	rooms := make(Rooms)
	puzzleReMatches := puzzleRe.FindAllStringSubmatch(input, -1)
	for _, match := range puzzleReMatches {
		if len(match) < 6 {
			panic("For some reason one match doesn't have all submatches")
		}
		roomID := rune(match[1][0])
		recursive := parseGrid(match[2])
		mundane := parseGrid(match[4])
		rooms[roomID] = &Room{
			recursive:    recursive,
			mundane:      mundane,
			mundanePaths: mundane.determineMundanePaths(),
		}
	}
	return rooms
}

func SolvePuzzle1(input string) int {
	rooms := parseInput(input)

	for index, room := range rooms {
		fmt.Printf("For room %q:\n%+v\n", index, room)
	}
	return 0
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
