package day06

import (
	"cmp"
	"container/heap"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Coordinate struct {
	X int
	Y int
}

type NodeMapValue = map[int]bool
type NodeMap = map[int]NodeMapValue
type NodeOccurrence = map[int]int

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

type NodeCoordinates = map[int]Coordinate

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

type DistanceMap = map[int]int
type PreviousMap = map[int]int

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

func SolvePuzzle2(input string) int {
	currentMap, currentOccurrence := parseInput(input)

	// Coordinates for puzzle input
	// coordinates := NodeCoordinates{
	// 	1: {47, 30, 0},
	// 	2: {29, 59, 0},
	// 	3: {56, 35, 0},
	// }

	// Coordinates for testvalues:
	// coordinates := NodeCoordinates{
	// 	1: {11, 20},
	// 	2: {10, 22},
	// 	3: {12, 20},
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

	fmt.Println(grid)

	return 0
}
