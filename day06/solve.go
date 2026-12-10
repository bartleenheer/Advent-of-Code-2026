package day06

import (
	"cmp"
	"container/heap"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Coordinate struct {
	X int
	Y int
}

type (
	NodeMapValue   = map[int]bool
	NodeMap        = map[int]NodeMapValue
	NodeOccurrence = map[int]int
)

func makeMapOfNodes(currentMap *NodeMap, currentOccurrence *NodeOccurrence, minimumConnections int) (NodeMap, NodeOccurrence) {
	newMap := make(NodeMap)
	newOccurrence := make(NodeOccurrence)

	for node, connections := range *currentMap {
		if minimumConnections != 0 && (*currentOccurrence)[node] < minimumConnections {
			continue
		}
		for connection := range connections {
			if newMap[node] == nil {
				newMap[node] = make(NodeMapValue)
			}
			if minimumConnections != 0 && (*currentOccurrence)[connection] < minimumConnections {
				continue
			}
			if !newMap[node][connection] {
				newMap[node][connection] = true
				newOccurrence[node]++
			}
			if !newMap[connection][node] {
				if newMap[connection] == nil {
					newMap[connection] = make(NodeMapValue)
				}
				newMap[connection][node] = true
				newOccurrence[connection]++
			}
		}
	}
	return newMap, newOccurrence
}

func parseInput(input string) (NodeMap, NodeOccurrence) {
	result := make(NodeMap)
	resultOccurrence := make(NodeOccurrence)
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		splitLine := strings.SplitN(line, "-", 2)
		node, err := strconv.Atoi(splitLine[0])
		if err != nil {
			fmt.Printf("Coultn't convert node %s to int\n", splitLine[0])
			panic("Something went wrong")
		}
		connections := strings.SplitSeq(splitLine[1], ",")
		for connection := range connections {
			connectionInt, err := strconv.Atoi(connection)
			if err != nil {
				fmt.Printf("Coultn't convert connection %s to int\n", connection)
				panic("Something went wrong")
			}
			if !result[node][connectionInt] {
				if result[node] == nil {
					result[node] = make(NodeMapValue)
				}
				result[node][connectionInt] = true
				resultOccurrence[node]++
			}
			if !result[connectionInt][node] {
				if result[connectionInt] == nil {
					result[connectionInt] = make(NodeMapValue)
				}
				result[connectionInt][node] = true
				resultOccurrence[connectionInt]++
			}
		}
	}
	return result, resultOccurrence
}

func SolvePuzzle1(input string) int {
	currentMap, currentOccurrence := parseInput(input)

	for len(currentMap) > 1 {
		currentMap, currentOccurrence = makeMapOfNodes(&currentMap, &currentOccurrence, 4)
	}

	for k := range currentMap {
		return k
	}
	return 0
}

type (
	NodeCoordinates map[int]Coordinate
	NodeDistances   = map[int]Distance
	Distance        struct {
		c Coordinate
		r float64
	}
)

// Heap Dijkstra implementation inspired by https://manuelfedele.github.io/posts/implementing-djikstra-algorithm-in-go
const Infinity = int(^uint(0) >> 1)

type heapItem struct {
	node     int
	distance int
}

type minHeap []heapItem

func (h *minHeap) Len() int           { return len(*h) }
func (h *minHeap) Less(i, j int) bool { return (*h)[i].distance < (*h)[j].distance }
func (h *minHeap) Swap(i, j int)      { (*h)[i], (*h)[j] = (*h)[j], (*h)[i] }
func (h *minHeap) Push(x any)         { *h = append(*h, x.(heapItem)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

type (
	DistanceMap = map[int]int
	PreviousMap = map[int]int
)

func DijkstraHeap(nodeMap *NodeMap, start int) (distance DistanceMap, previous PreviousMap) {
	distance = make(DistanceMap)
	previous = make(PreviousMap)

	for i := range *nodeMap {
		distance[i] = Infinity
		previous[i] = -1
	}
	distance[start] = 0

	pq := &minHeap{{node: start, distance: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		item := heap.Pop(pq).(heapItem)
		node := item.node

		if item.distance > distance[node] {
			continue
		}

		for neighborNode := range (*nodeMap)[node] {
			if alt := distance[node] + 1; alt < distance[neighborNode] {
				distance[neighborNode] = alt
				previous[neighborNode] = node
				heap.Push(pq, heapItem{node: neighborNode, distance: alt})
			}
		}
	}
	return distance, previous
}

func distanceFromTo(point1 Coordinate, point2 Coordinate) float64 {
	return math.Sqrt(math.Pow(float64(point2.X-point1.X), 2) + math.Pow(float64(point2.Y-point1.Y), 2))
}

func square(x float64) float64 {
	return x * x
}

func (g *NodeCoordinates) findPointByDistances(distances *NodeDistances) Coordinate {
	x1 := float64((*distances)[1].c.X)
	x2 := float64((*distances)[2].c.X)
	x3 := float64((*distances)[3].c.X)
	y1 := float64((*distances)[1].c.Y)
	y2 := float64((*distances)[2].c.Y)
	y3 := float64((*distances)[3].c.Y)
	r1 := (*distances)[1].r
	r2 := (*distances)[2].r
	r3 := (*distances)[3].r

	a := float64(-2*x1 + 2*x2)
	b := float64(-2*y1 + 2*y2)
	c := square(r1) - square(r2) - square(x1) + square(x2) - square(y1) + square(float64(y2))
	d := float64(-2*x2 + 2*x3)
	e := float64(-2*y2 + 2*y3)
	f := square(r2) - square(r3) - square(x2) + square(x3) - square(y2) + square(float64(y3))

	x := (c*e - f*b) / (e*a - b*d)
	y := (c*d - a*f) / (b*d - a*e)

	return Coordinate{X: int(math.Round(x)), Y: int(math.Round(y))}
}

type TransformFunc func(Coordinate) Coordinate

func rotateGrid(c Coordinate) Coordinate {
	return Coordinate{X: c.Y, Y: -c.X}
}

func flipVertically(c Coordinate) Coordinate {
	return Coordinate{X: c.X, Y: -c.Y}
}

func translateTransform(x, y int) TransformFunc {
	return func(c Coordinate) Coordinate {
		return Coordinate{X: c.X + x, Y: c.Y + y}
	}
}

func delta(point1, point2 Coordinate) Coordinate {
	return Coordinate{point1.X - point2.X, point1.Y - point2.Y}
}

func deltaWithTransforms(point1, point2 Coordinate, transforms *[]TransformFunc) Coordinate {
	point1 = applyTransformations(point1, transforms)
	point2 = applyTransformations(point2, transforms)
	return delta(point1, point2)
}

func applyTransformations(point Coordinate, transforms *[]TransformFunc) Coordinate {
	for _, transform := range *transforms {
		point = transform(point)
	}
	return point
}

func SolvePuzzle2(input string) int {
	currentMap, currentOccurrence := parseInput(input)
	searchedNode := 2026

	// Coordinates for puzzle input
	coordinates := NodeCoordinates{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}

	// Coordinates for testvalues:
	// coordinates := NodeCoordinates{
	// 	1: {X: 11, Y: 20},
	// 	2: {X: 10, Y: 22},
	// 	3: {X: 12, Y: 20},
	// }

	grid := make(NodeCoordinates)
	layer := 0
	for len(currentMap) > 1 {
		var corners []int
		for node, neighbours := range currentMap {
			if len(neighbours) == 2 {
				corners = append(corners, node)
			}
		}

		topLeft := corners[0]
		grid[topLeft] = Coordinate{layer, layer}
		distance, previous := DijkstraHeap(&currentMap, topLeft)
		slices.SortFunc(corners, func(corner1, corner2 int) int {
			return cmp.Compare(distance[corner1], distance[corner2])
		})
		topRight := corners[1]
		bottomLeft := corners[2]

		current := topRight
		for current != topLeft {
			grid[current] = Coordinate{layer + distance[current], layer}
			current = previous[current]
		}

		current = bottomLeft
		for current != topLeft {
			grid[current] = Coordinate{layer, layer + distance[current]}
			current = previous[current]
		}

		squareWidth := distance[topRight]
		bottomRight := corners[3]
		grid[bottomRight] = Coordinate{squareWidth, squareWidth}
		distance, previous = DijkstraHeap(&currentMap, bottomRight)

		current = topRight
		for current != bottomRight {
			grid[current] = Coordinate{squareWidth, squareWidth - distance[current]}
			current = previous[current]
		}

		current = bottomLeft
		for current != bottomRight {
			grid[current] = Coordinate{squareWidth - distance[current], squareWidth}
			current = previous[current]
		}

		currentMap, currentOccurrence = makeMapOfNodes(&currentMap, &currentOccurrence, 4)
		layer++
	}
	for k := range currentMap {
		grid[k] = Coordinate{layer, layer}
	}

	var transforms []TransformFunc
	knownNodes := slices.Collect(maps.Keys(coordinates))
	found := false
	attempt := 0
	for !found {
		pointsDeltaCorrect := true
		for i := 0; i < len(knownNodes)-1; i++ {
			for j := i + 1; j < len(knownNodes); j++ {
				node1 := knownNodes[i]
				node2 := knownNodes[j]
				currentDelta := deltaWithTransforms(grid[node1], grid[node2], &transforms)
				actualDelta := delta(coordinates[node1], coordinates[node2])
				if currentDelta != actualDelta {
					pointsDeltaCorrect = false
				}
			}
		}
		if pointsDeltaCorrect {
			break
		}
		if attempt > 10 {
			panic("This isn't working :(")
		}
		if attempt == 4 {
			transforms = []TransformFunc{flipVertically}
		} else {
			transforms = append(transforms, rotateGrid)
		}
		attempt++
	}

	translation := delta(coordinates[knownNodes[0]], applyTransformations(grid[knownNodes[0]], &transforms))
	transforms = append(transforms, translateTransform(translation.X, translation.Y))

	fmt.Println(applyTransformations(grid[searchedNode], &transforms))
	return 0
}
