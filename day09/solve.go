package day09

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

type Direction int

const (
	Default Direction = iota
	Above
	Below
	Left
	Right
)

var allDirections = [4]Direction{Above, Below, Left, Right}

type Tile rune

const (
	Obstruction Tile = '#'
	Damaged     Tile = '.'
	Vertical    Tile = '|'
	Horizontal  Tile = '-'
	BelowRight  Tile = 'F'
	BelowLeft   Tile = '7'
	AboveRight  Tile = 'L'
	AboveLeft   Tile = 'J'
)

var printTimeMap = map[Tile]int{
	Obstruction: 0,
	Damaged:     0,
	Vertical:    2,
	Horizontal:  3,
	BelowRight:  5,
	BelowLeft:   7,
	AboveRight:  11,
	AboveLeft:   13,
}

func (t *Tile) printTime() int {
	result, exists := printTimeMap[*t]
	if !exists {
		panic("Tile not in printTimeMap")
	}
	return result
}

type Row = []Tile
type Grid = []Row
type Coordinates struct {
	X int
	Y int
}

func ParseGrid(input string) Grid {
	lines := strings.Split(strings.Trim(input, "\n"), "\n")
	rows := make(Grid, len(lines))
	for i, line := range lines {
		rows[i] = Row(line)
	}
	return rows
}

func addPadding(grid *Grid, padTile Tile) Grid {
	height := len(*grid)
	newGrid := make(Grid, height)

	for i, row := range *grid {
		newGrid[i] = Row{padTile}
		newGrid[i] = append(newGrid[i], row...)
		newGrid[i] = append(newGrid[i], padTile)
	}

	newWidth := len(newGrid[0])
	getNewPaddingRow := func() Row { return Row(strings.Repeat(string(padTile), newWidth)) }
	newGrid = append(Grid{getNewPaddingRow()}, newGrid...)
	newGrid = append(newGrid, getNewPaddingRow())

	return newGrid
}

func PrintGrid(grid *Grid) {
	for _, row := range *grid {
		for _, cell := range row {
			fmt.Print(string(cell))
		}
		fmt.Println()
	}
}

func getTileAtCoordinates(grid *Grid, c Coordinates) Tile {
	return (*grid)[c.Y][c.X]
}

func canAttachToDirection(grid *Grid, c Coordinates, dir Direction, allowDamaged bool) bool {
	var directionCoordinates Coordinates
	allowedTiles := []Tile{}
	if allowDamaged {
		allowedTiles = append(allowedTiles, Damaged)
	}
	switch dir {
	case Above:
		directionCoordinates = Coordinates{c.X, c.Y - 1}
		allowedTiles = append(allowedTiles, Vertical, BelowRight, BelowLeft)
	case Below:
		directionCoordinates = Coordinates{c.X, c.Y + 1}
		allowedTiles = append(allowedTiles, Vertical, AboveRight, AboveLeft)
	case Left:
		directionCoordinates = Coordinates{c.X - 1, c.Y}
		allowedTiles = append(allowedTiles, Horizontal, AboveRight, BelowRight)
	case Right:
		directionCoordinates = Coordinates{c.X + 1, c.Y}
		allowedTiles = append(allowedTiles, Horizontal, AboveLeft, BelowLeft)
	}
	return slices.Contains(allowedTiles, getTileAtCoordinates(grid, directionCoordinates))
}

func determineTile(current Tile, availableDirections []Direction) Tile {
	if len(availableDirections) != 2 {
		return current
	}

	connectionMap := map[Tile][]Direction{
		Vertical:   {Above, Below},
		Horizontal: {Left, Right},
		BelowRight: {Below, Right},
		BelowLeft:  {Below, Left},
		AboveRight: {Above, Right},
		AboveLeft:  {Above, Left},
	}

	var option *Tile
	for tile, connections := range connectionMap {
		matched := len(Intersection(availableDirections, connections)) == 2
		if matched {
			if option != nil {
				return current
			}
			option = &tile
		}
	}
	return *option
}

func setTile(grid *Grid, c Coordinates, allowDamaged bool) bool {
	height := len(*grid)
	width := len((*grid)[0])
	if c.X <= 0 || c.Y <= 0 || c.X >= height-1 || c.Y >= width-1 {
		return false
	}
	currentTile := getTileAtCoordinates(grid, c)
	if currentTile != Damaged {
		return false
	}
	availableDirections := []Direction{}
	for _, direction := range allDirections {
		if canAttachToDirection(grid, c, direction, allowDamaged) {
			availableDirections = append(availableDirections, direction)
		}
	}

	newTile := determineTile(currentTile, availableDirections)
	if newTile != currentTile {
		// fmt.Printf("Changing tile from %s to %s at %v\n", string(currentTile), string(newTile), c)
		(*grid)[c.Y][c.X] = newTile
		// PrintGrid(grid)
		return true
	}
	return false
}

func calculateTime(g *Grid) int {
	totalTime := 0
	for i, row := range *g {
		for j, cell := range row {
			topFactor := int(math.Max(0, float64(i-1)))
			leftFactor := int(math.Max(0, float64(j-1))) * 1000
			totalTime += cell.printTime() * (1 + topFactor + leftFactor)
		}
	}
	return totalTime
}

func SolvePuzzle1(input string) int {
	grid := ParseGrid(input)
	paddedGrid := addPadding(&grid, Obstruction)

	superChanged := true
	for superChanged {
		superChanged = false

		changed := true
		for changed {
			changed = false
			for i := 1; i < len(grid)+1; i++ {
				for j := 1; j < len(grid)+1; j++ {
					if setTile(&paddedGrid, Coordinates{j, i}, true) {
						changed = true
						superChanged = true
					}
				}
			}
		}

		changed = true
		for changed {
			changed = false
			for i := 1; i < len(grid)+1; i++ {
				for j := 1; j < len(grid)+1; j++ {
					if setTile(&paddedGrid, Coordinates{j, i}, false) {
						changed = true
						superChanged = true
					}
				}
			}
		}
	}

	return calculateTime(&paddedGrid)
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}

// https://github.com/juliangruber/go-intersect/blob/master/intersect.go
// Simple has complexity: O(n^2)
func Intersection[T comparable](a []T, b []T) []T {
	set := make([]T, 0)

	for _, v := range a {
		if containsGeneric(b, v) {
			set = append(set, v)
		}
	}

	return set
}

func containsGeneric[T comparable](b []T, e T) bool {
	for _, v := range b {
		if v == e {
			return true
		}
	}
	return false
}
