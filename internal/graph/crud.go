package graph

import (
	"encoding/json"
	"fmt"
	"maps"
)

var _ DB = (*GraphDB)(nil)

func remEdge(edges []*Edge, source, target, rel string) ([]*Edge, bool) {
	filtered := make([]*Edge, 0, len(edges))
	found := false
	for _, e := range edges {
		if !found && e.Source == source && e.Target == target && e.Rel == rel {
			found = true
			continue
		}
		filtered = append(filtered, e)
	}
	return filtered, found
}

func (db *GraphDB) AddNode(id string, attrs map[string]any) error {
	_, ok := db.Nodes[id]
	if ok {
		return fmt.Errorf("node %s already exists", id)
	}
	if attrs == nil {
		attrs = make(map[string]any)
	}
	db.Nodes[id] = &Node{ID: id, Attrs: attrs}
	bytes, err := json.Marshal(attrs)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s", id, string(bytes))
	return db.appendLine("nodes.txt", line)
}

func (db *GraphDB) AddEdge(source, target, rel string, attrs map[string]any) error {
	_, ok := db.Nodes[source]
	if !ok {
		return fmt.Errorf("source node %s not found", source)
	}
	_, ok = db.Nodes[target]
	if !ok {
		return fmt.Errorf("target node %s not found", target)
	}
	for _, edge := range db.OutEdges[source] {
		if edge.Target == target && edge.Rel == rel {
			return fmt.Errorf("edge already exists")
		}
	}
	if attrs == nil {
		attrs = make(map[string]any)
	}
	edge := &Edge{Source: source, Target: target, Rel: rel, Attrs: attrs}
	db.OutEdges[source] = append(db.OutEdges[source], edge)
	db.InEdges[target] = append(db.InEdges[target], edge)
	bytes, err := json.Marshal(attrs)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s|%s|%s", source, target, rel, string(bytes))
	return db.appendLine("edges.txt", line)
}

func (db *GraphDB) UpdNode(id string, props map[string]any, remKeys []string) error {
	node, ok := db.Nodes[id]
	if !ok {
		return fmt.Errorf("node %s not found", id)
	}
	for _, key := range remKeys {
		delete(node.Attrs, key)
	}
	maps.Copy(node.Attrs, props)
	bytes, err := json.Marshal(node.Attrs)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s", id, string(bytes))
	return db.appendLine("nodes.txt", line)
}

func (db *GraphDB) UpdEdge(source, target, rel string, props map[string]any, remKeys []string) error {
	var targetEdge *Edge
	for _, edge := range db.OutEdges[source] {
		if edge.Target == target && edge.Rel == rel {
			targetEdge = edge
			break
		}
	}
	if targetEdge == nil {
		return fmt.Errorf("edge not found")
	}
	for _, key := range remKeys {
		delete(targetEdge.Attrs, key)
	}
	maps.Copy(targetEdge.Attrs, props)
	bytes, err := json.Marshal(targetEdge.Attrs)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("+%s|%s|%s|%s", source, target, rel, string(bytes))
	return db.appendLine("edges.txt", line)
}

func (db *GraphDB) DelNode(id string) error {
	_, ok := db.Nodes[id]
	if !ok {
		return fmt.Errorf("node %s not found", id)
	}
	delete(db.Nodes, id)

	for _, e := range db.OutEdges[id] {
		db.InEdges[e.Target], _ = remEdge(db.InEdges[e.Target], e.Source, e.Target, e.Rel)
	}
	delete(db.OutEdges, id)

	for _, e := range db.InEdges[id] {
		db.OutEdges[e.Source], _ = remEdge(db.OutEdges[e.Source], e.Source, e.Target, e.Rel)
	}
	delete(db.InEdges, id)
	line := fmt.Sprintf("-%s", id)
	return db.appendLine("nodes.txt", line)
}

func (db *GraphDB) DelEdge(source, target, rel string) error {
	var found bool
	db.OutEdges[source], found = remEdge(db.OutEdges[source], source, target, rel)
	if !found {
		return fmt.Errorf("edge %s -> %s (%s) not found", source, target, rel)
	}
	db.InEdges[target], _ = remEdge(db.InEdges[target], source, target, rel)
	line := fmt.Sprintf("-%s|%s|%s", source, target, rel)
	return db.appendLine("edges.txt", line)
}
