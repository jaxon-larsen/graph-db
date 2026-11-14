package graph

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Determines whether props satisfies all key-value pairs in where
func matchesProps(props map[string]any, where map[string]any) bool {
	for k, expected := range where {
		actual, exists := props[k]
		if !exists {
			return false
		}
		// This JSON stuff is done to normalize numeric types
		// JSON stores nums as float64, while the engine takes int input
		expectedJSON, _ := json.Marshal(expected)
		actualJSON, _ := json.Marshal(actual)
		if string(actualJSON) != string(expectedJSON) {
			return false
		}
	}
	return true
}

// Gets a node
func (db *GraphDB) GetNode(id string) (*Node, bool) {
	n, ok := db.Nodes[id]
	return n, ok
}

// Gets an edge
func (db *GraphDB) GetEdge(source, target, rel string) (*Edge, bool) {
	for _, e := range db.OutEdges[source] {
		if e.Target == target && e.Rel == rel {
			return e, true
		}
	}
	return nil, false
}

// Returns all nodes matching where, checking in source if provided, otherwise the whole db
func (db *GraphDB) MatchNodes(source []*Node, where map[string]any) []*Node {
	var matches []*Node
	if source != nil {
		for _, node := range source {
			if matchesProps(node.Props, where) {
				matches = append(matches, node)
			}
		}
	} else {
		for _, node := range db.Nodes {
			if matchesProps(node.Props, where) {
				matches = append(matches, node)
			}
		}
	}
	return matches
}

// Returns edges that match the source, target, relationship, and props
func (db *GraphDB) MatchEdges(source, target, rel string, where map[string]any) []*Edge {
	var matches []*Edge
	// Helper function to find prop matches and filter target and rel mismatches quickly
	checkEdge := func(edge *Edge) {
		if (target != "" && edge.Target != target) || (rel != "" && edge.Rel != rel) {
			return
		}
		if matchesProps(edge.Props, where) {
			matches = append(matches, edge)
		}
	}

	if source != "" {
		for _, edge := range db.OutEdges[source] {
			checkEdge(edge)
		}
	} else {
		for _, edges := range db.OutEdges {
			for _, edge := range edges {
				checkEdge(edge)
			}
		}
	}
	return matches
}

// Returns the full graph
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
func (db *GraphDB) Neighbors(source []*Node, direction, rel string, depth int) ([]*Node, error) {
	if len(source) == 0 {
		return []*Node{}, nil
	}
	if depth < 1 {
		depth = 1
	}
	currentLevel := make([]string, 0, len(source))
	visitedNodes := make(map[string]bool, len(source))
	initialIDs := make(map[string]bool, len(source))
	for _, n := range source {
		if n == nil {
			continue
		}
		if _, ok := db.Nodes[n.ID]; !ok {
			return nil, fmt.Errorf("node %s not found", n.ID)
		}
		currentLevel = append(currentLevel, n.ID)
		visitedNodes[n.ID] = true
		initialIDs[n.ID] = true
	}
	// Levels represent how many steps away nodes are
	// Checking `len(currentLevel) > 0` prevents cycles
	for step := 0; step < depth && len(currentLevel) > 0; step++ {
		var nextLevel []string
		for _, curr := range currentLevel {
			// Outgoing connections
			// Do not look at them if we are looking for InEdges
			if direction != "in" {
				for _, edge := range db.OutEdges[curr] {
					if rel != "" && edge.Rel != rel {
						continue
					}
					if !visitedNodes[edge.Target] {
						visitedNodes[edge.Target] = true
						nextLevel = append(nextLevel, edge.Target)
					}
				}
			}
			// Incoming connections
			// Do not look at them if we are looking for OutEdges
			if direction != "out" {
				for _, edge := range db.InEdges[curr] {
					if rel != "" && edge.Rel != rel {
						continue
					}
					if !visitedNodes[edge.Source] {
						visitedNodes[edge.Source] = true
						nextLevel = append(nextLevel, edge.Source)
					}
				}
			}
		}
		currentLevel = nextLevel
	}
	resultNodes := make([]*Node, 0, len(visitedNodes))
	for nodeID := range visitedNodes {
		if !initialIDs[nodeID] {
			resultNodes = append(resultNodes, db.Nodes[nodeID])
		}
	}
	return resultNodes, nil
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
	return []*Node{}, nil
}
