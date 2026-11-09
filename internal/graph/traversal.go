package graph

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Gets a node
func (db *GraphDB) GetNode(id string) (*Node, bool) {
	n, ok := db.Nodes[id]
	return n, ok
}

// Iterates through all nodes and looks for the one with the correct k:v pairs
func (db *GraphDB) MatchNodes(where map[string]any) []*Node {
	whereJSON := make(map[string]string, len(where))
	for k, v := range where {
		bytes, _ := json.Marshal(v)
		whereJSON[k] = string(bytes)
	}

	var matches []*Node
	for _, node := range db.Nodes {
		isMatch := true
		for key, expectedJSON := range whereJSON {
			actualVal, exists := node.Attrs[key]
			if !exists {
				isMatch = false
				break
			}
			actualBytes, _ := json.Marshal(actualVal)
			if string(actualBytes) != expectedJSON {
				isMatch = false
				break
			}
		}
		if isMatch {
			matches = append(matches, node)
		}
	}
	return matches
}

// Prints the full graph
func (db *GraphDB) Dump() ([]*Node, []*Edge) {
	allNodes := make([]*Node, 0, len(db.Nodes))
	for _, node := range db.Nodes {
		allNodes = append(allNodes, node)
	}
	var allEdges []*Edge
	for _, edgeList := range db.OutEdges {
		for _, edge := range edgeList {
			allEdges = append(allEdges, edge)
		}
	}
	return allNodes, allEdges
}

// Implements BFS, starting at `id`, for `depth` hops
func (db *GraphDB) Neighbors(id string, depth int) ([]*Node, []*Edge, error) {
	_, ok := db.Nodes[id]
	if !ok {
		return nil, nil, fmt.Errorf("node %s not found", id)
	}
	if depth < 1 {
		depth = 1
	}

	type edgeKey struct {
		source, target, rel string
	}
	seenEdges := make(map[edgeKey]bool)
	var collectedEdges []*Edge

	currentLevel := []string{id}
	visitedNodes := make(map[string]bool)
	visitedNodes[id] = true
	// Levels represent how many steps away nodes are
	// Checking `len(currentLevel) > 0` prevents cycles
	for step := 0; step < depth && len(currentLevel) > 0; step++ {
		var nextLevel []string
		for _, curr := range currentLevel {
			// Outgoing connections
			for _, edge := range db.OutEdges[curr] {
				k := edgeKey{edge.Source, edge.Target, edge.Rel}
				if !seenEdges[k] {
					seenEdges[k] = true
					collectedEdges = append(collectedEdges, edge)
				}
				if !visitedNodes[edge.Target] {
					visitedNodes[edge.Target] = true
					nextLevel = append(nextLevel, edge.Target)
				}
			}
			// Incoming connections
			for _, edge := range db.InEdges[curr] {
				k := edgeKey{edge.Source, edge.Target, edge.Rel}
				if !seenEdges[k] {
					seenEdges[k] = true
					collectedEdges = append(collectedEdges, edge)
				}
				if !visitedNodes[edge.Source] {
					visitedNodes[edge.Source] = true
					nextLevel = append(nextLevel, edge.Source)
				}
			}
		}
		currentLevel = nextLevel
	}

	resultNodes := make([]*Node, 0, len(visitedNodes))
	for nodeID := range visitedNodes {
		resultNodes = append(resultNodes, db.Nodes[nodeID])
	}
	return resultNodes, collectedEdges, nil
}

// Executes BFS and returns the shortest path
func (db *GraphDB) ShortestPath(from, to string) ([]*Node, error) {
	if _, ok := db.Nodes[from]; !ok {
		return nil, fmt.Errorf("'from' node %s not found", from)
	}
	if _, ok := db.Nodes[to]; !ok {
		return nil, fmt.Errorf("'to' node %s not found", to)
	}
	if from == to {
		return []*Node{db.Nodes[from]}, nil
	}

	parent := map[string]string{from: ""}
	queue := []string{from}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr == to {
			var pathIDs []string
			for at := to; at != ""; at = parent[at] {
				pathIDs = append(pathIDs, at)
			}
			slices.Reverse(pathIDs)
			nodePath := make([]*Node, len(pathIDs))
			for i, id := range pathIDs {
				nodePath[i] = db.Nodes[id]
			}
			return nodePath, nil
		}

		for _, edge := range db.OutEdges[curr] {
			if _, visited := parent[edge.Target]; !visited {
				parent[edge.Target] = curr
				queue = append(queue, edge.Target)
			}
		}
	}
	return nil, fmt.Errorf("no path found between %s and %s", from, to)
}
