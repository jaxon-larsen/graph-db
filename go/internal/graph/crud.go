package graph

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

var _ DB = (*GraphDB)(nil)

// Helper to remove a matching edge from the in or out edges slices
func delEdgeFromSlice(edges []*Edge, source, target, rel string) []*Edge {
	return slices.DeleteFunc(edges, func(e *Edge) bool {
		return e.Source == source && e.Target == target && e.Rel == rel
	})
}

// Disallow bad parameters
func validateIdentifier(name string, val string) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("%s cannot be empty", name)
	}
	if strings.Contains(val, "|") {
		return fmt.Errorf("%s cannot contain '|'", name)
	}
	if strings.Contains(val, "\n") || strings.Contains(val, "\r") {
		return fmt.Errorf("%s cannot contain newlines", name)
	}
	return nil
}

// Appends a new node to memory and storage
func (db *GraphDB) AddNode(id string, props map[string]any) error {
	if err := validateIdentifier("node id", id); err != nil {
		return err
	}
	if _, ok := db.Nodes[id]; ok {
		return fmt.Errorf("node %s already exists", id)
	}
	if props == nil {
		props = make(map[string]any)
	}
	bytes, err := json.Marshal(props)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s", id, string(bytes))
	if err := db.appendLines("nodes.wal", line); err != nil {
		return err
	}
	db.Nodes[id] = &Node{ID: id, Props: props}
	return nil
}

// Appends a new edge to memory and storage
func (db *GraphDB) AddEdge(source, target, rel string, props map[string]any) error {
	if err := validateIdentifier("source", source); err != nil {
		return err
	}
	if err := validateIdentifier("target", target); err != nil {
		return err
	}
	if err := validateIdentifier("relation", rel); err != nil {
		return err
	}
	if _, ok := db.Nodes[source]; !ok {
		return fmt.Errorf("source node %s not found", source)
	}
	if _, ok := db.Nodes[target]; !ok {
		return fmt.Errorf("target node %s not found", target)
	}
	for _, edge := range db.OutEdges[source] {
		if edge.Target == target && edge.Rel == rel {
			return fmt.Errorf("edge %s -> %s (%s) already exists", source, target, rel)
		}
	}
	if props == nil {
		props = make(map[string]any)
	}
	edge := &Edge{Source: source, Target: target, Rel: rel, Props: props}
	bytes, err := json.Marshal(props)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s|%s|%s", source, target, rel, string(bytes))
	if err := db.appendLines("edges.wal", line); err != nil {
		return err
	}
	db.OutEdges[source] = append(db.OutEdges[source], edge)
	db.InEdges[target] = append(db.InEdges[target], edge)
	return nil
}

// Updates node in memory and storage
func (db *GraphDB) UpdNode(id string, props map[string]any, delKeys []string) error {
	node, ok := db.Nodes[id]
	if !ok {
		return fmt.Errorf("node %s not found", id)
	}
	if node.Props == nil {
		node.Props = make(map[string]any)
	}
	newProps := make(map[string]any, len(node.Props))
	maps.Copy(newProps, node.Props)
	for _, key := range delKeys {
		delete(newProps, key)
	}
	maps.Copy(newProps, props)
	bytes, err := json.Marshal(newProps)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s", id, string(bytes))
	if err := db.appendLines("nodes.wal", line); err != nil {
		return err
	}
	node.Props = newProps
	return nil
}

// Updates edge in memory and storage
func (db *GraphDB) UpdEdge(source, target, rel string, props map[string]any, delKeys []string) error {
	var targetEdge *Edge
	for _, edge := range db.OutEdges[source] {
		if edge.Target == target && edge.Rel == rel {
			targetEdge = edge
			break
		}
	}
	if targetEdge == nil {
		return fmt.Errorf("edge %s -> %s (%s) not found", source, target, rel)
	}
	if targetEdge.Props == nil {
		targetEdge.Props = make(map[string]any)
	}
	newProps := make(map[string]any, len(targetEdge.Props))
	maps.Copy(newProps, targetEdge.Props)
	for _, key := range delKeys {
		delete(newProps, key)
	}
	maps.Copy(newProps, props)
	bytes, err := json.Marshal(newProps)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s|%s|%s", source, target, rel, string(bytes))
	if err := db.appendLines("edges.wal", line); err != nil {
		return err
	}
	targetEdge.Props = newProps
	return nil
}

// Removes node and updates corresponding edges in memory and storage
func (db *GraphDB) DelNode(id string) error {
	if _, ok := db.Nodes[id]; !ok {
		return fmt.Errorf("node %s not found", id)
	}
	// Write tombstones for all connected edges in one call
	var edgeTombstones []string
	for _, e := range db.OutEdges[id] {
		edgeTombstones = append(edgeTombstones, fmt.Sprintf("-%s|%s|%s", e.Source, e.Target, e.Rel))
	}
	for _, e := range db.InEdges[id] {
		if e.Source != id {
			edgeTombstones = append(edgeTombstones, fmt.Sprintf("-%s|%s|%s", e.Source, e.Target, e.Rel))
		}
	}
	if err := db.appendLines("edges.wal", edgeTombstones...); err != nil {
		return err
	}
	line := fmt.Sprintf("-%s", id)
	if err := db.appendLines("nodes.wal", line); err != nil {
		return err
	}
	for _, e := range db.OutEdges[id] {
		if e.Target != id {
			db.InEdges[e.Target] = delEdgeFromSlice(db.InEdges[e.Target], e.Source, e.Target, e.Rel)
		}
	}
	for _, e := range db.InEdges[id] {
		if e.Source != id {
			db.OutEdges[e.Source] = delEdgeFromSlice(db.OutEdges[e.Source], e.Source, e.Target, e.Rel)
		}
	}
	delete(db.OutEdges, id)
	delete(db.InEdges, id)
	delete(db.Nodes, id)
	return nil
}

// Removes in and out edges in memory and storage
func (db *GraphDB) DelEdge(source, target, rel string) error {
	var found bool
	for _, edge := range db.OutEdges[source] {
		if edge.Target == target && edge.Rel == rel {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("edge %s -> %s (%s) not found", source, target, rel)
	}
	line := fmt.Sprintf("-%s|%s|%s", source, target, rel)
	if err := db.appendLines("edges.wal", line); err != nil {
		return err
	}
	db.OutEdges[source] = delEdgeFromSlice(db.OutEdges[source], source, target, rel)
	db.InEdges[target] = delEdgeFromSlice(db.InEdges[target], source, target, rel)
	return nil
}
