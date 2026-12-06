package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Node struct {
	id         int
	neighbours map[int]Node
}

type Graph struct {
	nodes map[int]*Node
}

func NewGraph() *Graph {
	return &Graph{nodes: make(map[int]*Node)}
}

func NewNode(id int) *Node {
	return &Node{id: id, neighbours: make(map[int]Node)}
}

func (g *Graph) addNode(n *Node) {
	g.nodes[n.id] = n
}

func (g *Graph) hasNodeWithId(id int) bool {
	_, ok := g.nodes[id]
	return ok
}

func (g *Graph) connectNodes(id1, id2 int) {
	node1 := g.nodes[id1]
	node2 := g.nodes[id2]
	g.nodes[id1].neighbours[id2] = *node2
	g.nodes[id2].neighbours[id1] = *node1
}

func (g *Graph) deleteNode(id int) {
	nodeNeighbours := slices.Collect(maps.Keys(g.nodes[id].neighbours))
	// unlink neighbours
	for _, neighId := range nodeNeighbours {
		delete(g.nodes[neighId].neighbours, id)
	}
	delete(g.nodes, id)

}

func parseOneLine(line string) (int, []int) {
	tmp := strings.Split(line, "-")
	nodeStr, neighboursStr := tmp[0], tmp[1]
	node := Must(strconv.Atoi(nodeStr))
	neighboursSlice := strings.Split(neighboursStr, ",")
	neighbours := make([]int, len(neighboursSlice))
	for i, n := range neighboursSlice {
		neighbours[i] = Must(strconv.Atoi(n))
	}
	return node, neighbours
}

func loadDefsFromFile(fn string) []string {
	f, err := os.Open(fn)
	if err != nil {
		panic("open")
	}
	defer f.Close()
	ret := []string{}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ret = append(ret, sc.Text())
	}

	return ret
}

func makeDefs(lines []string) map[int][]int {
	ret := make(map[int][]int)
	for _, line := range lines {
		node, neighbours := parseOneLine(line)
		ret[node] = neighbours
	}
	return ret
}

func Must[T any](obj T, err error) T {
	if err != nil {
		panic(err)
	}
	return obj
}

func buildGraph(defs map[int][]int) *Graph {
	ret := NewGraph()
	for nodeId, neighbours := range defs {
		if !ret.hasNodeWithId(nodeId) {
			ret.addNode(NewNode(nodeId))
		}
		for _, neighbourId := range neighbours {
			if !ret.hasNodeWithId(neighbourId) {
				ret.addNode(NewNode(neighbourId))
			}
			ret.connectNodes(nodeId, neighbourId)
		}
	}
	return ret
}

func findCentre(g *Graph) *Node {
	// delete corner and edge nodes until there is only one left
	for len(g.nodes) > 1 {
		var idsToDelete []int
		for _, n := range g.nodes {
			if len(n.neighbours) == 2 || len(n.neighbours) == 3 {
				idsToDelete = append(idsToDelete, n.id)
			}
		}
		for _, id := range idsToDelete {
			g.deleteNode(id)
		}
	}
	// one node left at this point
	for _, v := range g.nodes {
		return v
	}
	// not reached
	return nil
}

func main() {
	// defs := makeDefs(loadDefsFromFile("example.txt"))
	defs := makeDefs(loadDefsFromFile("input.txt"))
	g := buildGraph(defs)

	// part 1
	centre := findCentre(g)
	fmt.Println(centre.id)

}
