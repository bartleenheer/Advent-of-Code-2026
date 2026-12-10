package day10

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"spissable/advent-of-go-template/day06"
	"spissable/advent-of-go-template/day09"
	"strings"
)

type (
	Tile            = day09.Tile
	Coordinates     = day09.Coordinates
	Grid            = day09.Grid
	Row             = day09.Row
	NodeMapValue    = day06.NodeMapValue
	NodeMap         = day06.NodeMap
	NodeCoordinates = map[int]Coordinates
	CoordinatesNode = map[Coordinates]int
)

const (
	Crystal Tile = '#'
	Path    Tile = '.'
	Robot   Tile = '@'
	Shelter Tile = 'S'
)

var (
	robotRe   = regexp.MustCompile(string(Robot))
	shelterRe = regexp.MustCompile(string(Shelter))
)

func ParseGrid(input string) (Grid, []Coordinates, []Coordinates) {
	lines := strings.Split(strings.Trim(input, "\n"), "\n")
	rows := make(Grid, len(lines))
	var (
		robots   []Coordinates
		shelters []Coordinates
	)
	for i, line := range lines {
		rows[i] = Row(line)
		foundRobots := robotRe.FindAllStringIndex(line, -1)
		for _, robot := range foundRobots {
			robots = append(robots, Coordinates{X: robot[0], Y: i})
		}
		foundShelters := shelterRe.FindAllStringIndex(line, -1)
		for _, shelter := range foundShelters {
			shelters = append(shelters, Coordinates{X: shelter[0], Y: i})
		}
	}
	return rows, robots, shelters
}

func getTileAtCoordinates(grid *Grid, c Coordinates) Tile {
	return (*grid)[c.Y][c.X]
}

func BuildNodeMap(g *Grid, start Coordinates, nodeMap *NodeMap, coordinatesNode *CoordinatesNode) int {
	_, exists := (*coordinatesNode)[start]
	if exists {
		return -1
	}
	visitedNodes := slices.Collect(maps.Values(*coordinatesNode))
	currentNode := 0
	if len(visitedNodes) == 0 {
		currentNode = 0
	} else {
		currentNode = slices.Max(visitedNodes) + 1
	}
	(*coordinatesNode)[start] = currentNode

	// If it's a crystal, return
	if getTileAtCoordinates(g, start) == Crystal {
		return -1
	}

	neighbours := []Coordinates{
		{X: start.X, Y: start.Y - 1},
		{X: start.X, Y: start.Y + 1},
		{X: start.X - 1, Y: start.Y},
		{X: start.X + 1, Y: start.Y},
	}

	for _, neighbour := range neighbours {
		if node := BuildNodeMap(g, neighbour, nodeMap, coordinatesNode); node != -1 {
			if (*nodeMap)[currentNode] == nil {
				(*nodeMap)[currentNode] = make(NodeMapValue)
			}
			if (*nodeMap)[node] == nil {
				(*nodeMap)[node] = make(NodeMapValue)
			}
			(*nodeMap)[currentNode][node] = true
			(*nodeMap)[node][currentNode] = true
		}
	}

	return currentNode
}

func SolvePuzzle1(input string) int {
	grids := strings.SplitSeq(input, "\n\n")
	result := 1
	for grid := range grids {
		parsedGrid, robots, shelters := ParseGrid(grid)

		var (
			nodeMap         = make(NodeMap)
			coordinatesNode = make(CoordinatesNode)
		)

		robotResult := 0
		for i, robot := range robots {
			start := BuildNodeMap(&parsedGrid, robot, &nodeMap, &coordinatesNode)
			distance, previous := day06.DijkstraHeap(&nodeMap, start)
			fmt.Println(previous)
			shelterNode := coordinatesNode[shelters[i]]
			robotResult += distance[shelterNode]
		}
		result *= robotResult
	}

	return result
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
