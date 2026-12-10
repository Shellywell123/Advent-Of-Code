package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type node struct {
	Id          int
	Connections []int
}

func Parse(filename string) map[int]node {
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	nodes := map[int]node{}

	for fscanner.Scan() {
		line := fscanner.Text()
		nodesInfoString := strings.Split(line, "-")
		ID, _ := strconv.Atoi(nodesInfoString[0])
		connectionsInfoString := strings.Split(nodesInfoString[1], ",")
		connections := []int{}
		for _, c := range connectionsInfoString {
			connectionID, _ := strconv.Atoi(c)
			connections = append(connections, connectionID)

			// also reverse nodes here
			// 1 -> 4,6
			// 4 -> 1
			// 6 -> 1

			_, alreadyExists := nodes[connectionID]
			if alreadyExists {
				// update any missing values
				if !slices.Contains(nodes[connectionID].Connections, ID) {
					newConnections := []int{}
					newConnections = append(newConnections, nodes[connectionID].Connections...)
					newConnections = append(newConnections, ID)
					nodes[connectionID] = node{connectionID, newConnections}
				}
			} else {
				// write a new entry
				nodes[connectionID] = node{connectionID, []int{ID}}
			}
		}

		newNode := node{}
		newNode.Id = ID
		_, alreadyExists := nodes[ID]
		if alreadyExists {
			// update any missing values
			if !slices.Contains(nodes[ID].Connections, ID) {
				newConnections := []int{}
				newConnections = append(newConnections, nodes[ID].Connections...)
				newConnections = append(newConnections, connections...)
				nodes[ID] = node{ID, newConnections}
			}
		} else {
			newNode.Connections = connections
			nodes[ID] = newNode
		}
	}

	return nodes
}

func tryFindPath(path []node, from node, to node, nodes map[int]node) (bool, []node) {

	if slices.Contains(from.Connections, to.Id) {
		path = append(path, to)
		return true, path
	}

	for _, c := range from.Connections {

		_, inAvalibleNodes := nodes[c]
		if !inAvalibleNodes {
			continue
		}

		trialPath := []node{}
		trialPath = append(trialPath, path...)
		trialPath = append(trialPath, nodes[c])

		trialNodes := make(map[int]node)
		maps.Copy(trialNodes, nodes)
		delete(trialNodes, c)

		pathFound, path := tryFindPath(trialPath, nodes[c], to, trialNodes)
		if pathFound {
			return true, path
		}

	}
	return false, path
}

// WIP replaceing code in part 1.
func SolveLayer0(corners map[int]node, edges map[int]node, grid [][]int) [][]int {
	// lets try and work our way fully around the circumfrence

	// corner 1 -----> corner 2
	//                    |
	//                    |
	//                    |
	//                    v
	// corner4 < ----- corner 3
	// a := firstCorner

	// organised by value so that grid is consisted
	cornersSorted := slices.Sorted(maps.Keys(corners))

	firstCorner := corners[cornersSorted[0]]
	a := firstCorner

	delete(corners, a.Id)
	lastCorner := node{}
	circumfrence := [][]node{}

	for len(corners) > 0 {
		for i := 1; i < len(cornersSorted); i++ {
			b := corners[cornersSorted[i]]
			if a.Id == b.Id {
				continue
			}
			found, path := tryFindPath([]node{a}, a, b, edges)
			if found {
				delete(corners, b.Id)
				a = b
				lastCorner = b
				circumfrence = append(circumfrence, path)
				break
			}
		}
	}

	// lets try and work our way fully around the circumfrence

	// corner 1       corner 2
	//
	//   ^
	//   |
	//   |
	// corner4       corner 3
	found, path := tryFindPath([]node{lastCorner}, lastCorner, firstCorner, edges)
	if found {
		circumfrence = append(circumfrence, path)
	}

	// update grid

	// corner a -> corner b
	for i, n := range circumfrence[0] {
		grid[0][i] = n.Id
	}

	// corner b -> corner c
	for i, n := range circumfrence[1] {
		grid[i][len(circumfrence[1])-1] = n.Id
	}

	// corner c -> corner d
	for i := len(circumfrence[2]) - 1; i >= 0; i-- {
		grid[len(circumfrence[2])-1][len(circumfrence[2])-i-1] = circumfrence[2][i].Id
	}

	// // corner d -> corner a
	for i := len(circumfrence[3]) - 1; i >= 0; i-- {
		grid[len(circumfrence[3])-1-i][0] = circumfrence[3][i].Id
	}

	return grid

}

func findNextLayerCorners(nLayer int, inside map[int]node, grid [][]int) (node, node, node, node, map[int]node) {
	// we can find the next set or inner corders by looking for connections to both corner edges

	// x  1 2 3 y
	// 12 a ? b 4
	// 11 ?   ? 5
	// 10 c ? d 6
	//    9 8 7

	// a must connect to 1,12
	// b must connect to 3,4
	// c must connect to 6,7
	// d must connect to 9,10

	a := node{}
	b := node{}
	c := node{}
	d := node{}

	au := grid[nLayer-1][nLayer]
	al := grid[nLayer][nLayer-1]

	bu := grid[nLayer-1][len(grid[0])-1-nLayer]
	br := grid[nLayer][len(grid[0])-nLayer]

	cd := grid[len(grid)-nLayer][len(grid[0])-1-nLayer]
	cr := grid[len(grid)-1-nLayer][len(grid[0])-nLayer]

	dd := grid[len(grid)-nLayer][nLayer]
	dl := grid[len(grid)-1-nLayer][nLayer-1]

	for _, n := range inside {

		if slices.Contains(n.Connections, al) && slices.Contains(n.Connections, au) {
			a = n
			continue
		}

		if slices.Contains(n.Connections, bu) && slices.Contains(n.Connections, br) {
			b = n
			continue
		}

		if slices.Contains(n.Connections, cd) && slices.Contains(n.Connections, cr) {
			c = n
			continue
		}

		if slices.Contains(n.Connections, dl) && slices.Contains(n.Connections, dd) {
			d = n
			continue
		}
	}

	// remove found corners from list of inside nodes
	foundCorners := []node{a, b, c, d}
	for _, n := range foundCorners {
		delete(inside, n.Id)
	}

	return a, b, c, d, inside
}

func findNextLayerEdges(edges map[int]node, inside map[int]node) (map[int]node, map[int]node) {

	// find inner edges
	innerEdges := map[int]node{}
	for _, insideNode := range inside {
		for _, edgeNode := range edges {
			if slices.Contains(insideNode.Connections, edgeNode.Id) {
				innerEdges[insideNode.Id] = insideNode
			}
		}
	}

	for _, i := range innerEdges {
		delete(inside, i.Id)
	}

	return innerEdges, inside
}

func connectCornersAndUpdateGrid(nLayer int, grid [][]int, a node, b node, c node, d node, nodes map[int]node) ([][]int, map[int]node) {
	circumfrence := [][]node{}

	found, path := tryFindPath([]node{a}, a, b, nodes)
	if found {
		circumfrence = append(circumfrence, path)
	}

	found, path = tryFindPath([]node{b}, b, c, nodes)
	if found {
		circumfrence = append(circumfrence, path)
	}

	found, path = tryFindPath([]node{d}, d, c, nodes)
	if found {
		circumfrence = append(circumfrence, path)
	}

	found, path = tryFindPath([]node{a}, a, d, nodes)
	if found {
		circumfrence = append(circumfrence, path)
	}

	// update grid

	// corner a -> b
	for i, n := range circumfrence[0] {
		grid[nLayer][i+nLayer] = n.Id
	}

	// // corner b -> cc
	for i, n := range circumfrence[1] {
		grid[i+nLayer][len(circumfrence[1])-1+nLayer] = n.Id
	}

	// // corner d -> c
	for i, n := range circumfrence[2] {
		grid[len(circumfrence[1])-1+nLayer][i+nLayer] = n.Id
	}

	// corner a -> d
	for i, n := range circumfrence[3] {
		grid[i+nLayer][nLayer] = n.Id
	}

	circumfrenceFull := map[int]node{}
	for i := 0; i < len(circumfrence); i++ {
		for j := 0; j < len(circumfrence[0]); j++ {
			circumfrenceFull[circumfrence[i][j].Id] = nodes[circumfrence[i][j].Id]
		}
	}

	return grid, circumfrenceFull
}

func printGrid(grid [][]int) {
	fmt.Println()
	fmt.Printf("   ")
	for x := 0; x < len(grid[0]); x++ {
		fmt.Printf("  %02d ", x)
	}
	fmt.Println()
	fmt.Printf("   +")
	for x := 0; x < len(grid[0]); x++ {
		fmt.Printf("-----")
	}
	fmt.Println()
	for y := 0; y < len(grid); y++ {
		fmt.Printf("%02d |", y)
		for x := 0; x < len(grid[0]); x++ {
			if grid[y][x] == 0 {
				fmt.Printf("---- ")
			} else {
				fmt.Printf("%04d ", grid[y][x])
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func Part1(filename string, debug bool) int {
	nodes := Parse(filename)

	corners := map[int]node{}
	edges := map[int]node{}
	inside := map[int]node{}

	for _, n := range nodes {

		switch len(n.Connections) {
		case 2:
			corners[n.Id] = n
		case 3:
			edges[n.Id] = n
		case 4:
			inside[n.Id] = n
		}
	}

	// make grid
	gridSize := int(math.Sqrt(float64(len(nodes))))
	grid := make([][]int, gridSize)
	for i := range grid {
		grid[i] = make([]int, gridSize)
	}

	// discover layers
	nLayer := 0
	nLayers := int(math.Ceil(float64(gridSize) / float64(2)))

	grid = SolveLayer0(corners, edges, grid)

	if debug {
		fmt.Println()
		fmt.Println("layer ", nLayer, " complete")
		nLayer++
		printGrid(grid)
	}

	lastLayersEdges := edges

	for nLayer < nLayers-1 {

		a, b, c, d, inside := findNextLayerCorners(nLayer, inside, grid)

		grid[nLayer][nLayer] = a.Id
		grid[nLayer][len(grid[0])-1-nLayer] = b.Id
		grid[len(grid)-1-nLayer][len(grid)-1-nLayer] = c.Id
		grid[len(grid)-1-nLayer][nLayer] = d.Id

		innerEdges, inside := findNextLayerEdges(lastLayersEdges, inside)
		grid, lastLayersEdges = connectCornersAndUpdateGrid(nLayer, grid, a, b, c, d, innerEdges)

		if debug {
			fmt.Println()
			fmt.Println("layer ", nLayer, " complete")
			nLayer++
			printGrid(grid)
		}
	}

	// we should only have 1 node in the last layer
	ans := 0
	for _, n := range inside {
		ans = n.Id
	}

	return ans
}

// Part 2 I did on paper
// I noticed my x coords where a simple offset and my y coords were mirrored with an offset
//
// coord  my coords    example coords
// 001)  x=27, y=36 -> x=47, y=30
// 002)  x=09, y=07 -> x=29, y=59
// 003)  x=36, y=31 -> x=26, y=35
//
// x -> x +20
// y -> (41-y)+25
//
// 2026) x=10, y=14 -> x=30, y=52
// ans = 30,52

func main() {
	fmt.Println("Advent-Of-Code 2026 - Day06")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt", true))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt", true))
}
