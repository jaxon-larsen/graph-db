package graph

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Reads in a file and splits it into lines. Returns nil, nil if file does not exist.
func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// Writes one or more lines to a file
func (db *GraphDB) appendLines(filename string, lines ...string) error {
	if len(lines) == 0 {
		return nil
	}
	path := filepath.Join(db.Path, filename)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	for _, line := range lines {
		if _, err := file.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return nil
}

// Replays instructions in `nodes.wal` and `edges.wal` to update memory
func Open(path string) (*GraphDB, error) {
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, err
	}
	db := NewGraph(path)
	nodeLines, err := readLines(filepath.Join(path, "nodes.wal"))
	if err != nil {
		return nil, err
	}
	for _, line := range nodeLines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "+") {
			// `p[0]` is ID, `p[1]` is props
			p := strings.SplitN(line[1:], "|", 2)
			var props map[string]any
			if len(p) == 2 {
				if err := json.Unmarshal([]byte(p[1]), &props); err != nil {
					return nil, err
				}
			} else {
				return nil, fmt.Errorf("invalid record")
			}
			if props == nil {
				props = make(map[string]any)
			}
			db.Nodes[p[0]] = &Node{ID: p[0], Props: props}
		} else if strings.HasPrefix(line, "-") {
			delete(db.Nodes, line[1:])
		}
	}
	edgeLines, err := readLines(filepath.Join(path, "edges.wal"))
	if err != nil {
		return nil, err
	}
	for _, line := range edgeLines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "+") {
			// `p[0]` is source ID, `p[1]` is target ID,
			// `p[2]` is relationship, `p[3]` is props
			p := strings.SplitN(line[1:], "|", 4)
			if len(p) != 4 {
				return nil, fmt.Errorf("invalid edge record")
			}
			// Only restore edges that are not dangling
			if db.Nodes[p[0]] != nil && db.Nodes[p[1]] != nil {
				var props map[string]any
				if err := json.Unmarshal([]byte(p[3]), &props); err != nil {
					return nil, err
				}
				if props == nil {
					props = make(map[string]any)
				}
				db.OutEdges[p[0]] = delEdgeFromSlice(db.OutEdges[p[0]], p[0], p[1], p[2])
				db.InEdges[p[1]] = delEdgeFromSlice(db.InEdges[p[1]], p[0], p[1], p[2])
				edge := &Edge{Source: p[0], Target: p[1], Rel: p[2], Props: props}
				db.OutEdges[p[0]] = append(db.OutEdges[p[0]], edge)
				db.InEdges[p[1]] = append(db.InEdges[p[1]], edge)
			}
		} else if strings.HasPrefix(line, "-") {
			// `p[0]` is source ID, `p[1]` is target ID,
			// `p[2]` is relationship
			p := strings.SplitN(line[1:], "|", 3)
			if len(p) == 3 {
				db.OutEdges[p[0]] = delEdgeFromSlice(db.OutEdges[p[0]], p[0], p[1], p[2])
				db.InEdges[p[1]] = delEdgeFromSlice(db.InEdges[p[1]], p[0], p[1], p[2])
			}
		}
	}
	return db, nil
}

// Writes live memory to files to remove tombstones and stale updates
func (db *GraphDB) Compact() error {
	if err := os.MkdirAll(db.Path, 0755); err != nil {
		return err
	}
	var nodes strings.Builder
	for id := range db.Nodes {
		props := db.Nodes[id].Props
		if props == nil {
			props = make(map[string]any)
		}
		bytes, err := json.Marshal(props)
		if err != nil {
			return err
		}
		fmt.Fprintf(&nodes, "+%s|%s\n", id, string(bytes))
	}
	var edges strings.Builder
	// Iterate only over `OutEdges`; it has everything we need
	for _, edgeList := range db.OutEdges {
		for _, edge := range edgeList {
			props := edge.Props
			if props == nil {
				props = make(map[string]any)
			}
			bytes, err := json.Marshal(props)
			if err != nil {
				return err
			}
			fmt.Fprintf(&edges, "+%s|%s|%s|%s\n", edge.Source, edge.Target, edge.Rel, string(bytes))
		}
	}
	// Write to tmp files at first to guarantee safety
	nodesTmp := filepath.Join(db.Path, "nodes.wal.tmp")
	edgesTmp := filepath.Join(db.Path, "edges.wal.tmp")
	if err := os.WriteFile(nodesTmp, []byte(nodes.String()), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(edgesTmp, []byte(edges.String()), 0644); err != nil {
		_ = os.Remove(nodesTmp)
		return err
	}
	nodesPath := filepath.Join(db.Path, "nodes.wal")
	edgesPath := filepath.Join(db.Path, "edges.wal")
	// Handle errors during renaming
	if err := os.Rename(nodesTmp, nodesPath); err != nil {
		_ = os.Remove(nodesTmp)
		_ = os.Remove(edgesTmp)
		return err
	}
	if err := os.Rename(edgesTmp, edgesPath); err != nil {
		_ = os.Remove(edgesTmp)
		return err
	}
	return nil
}

// DESTROY EVERYTHING
func (db *GraphDB) Wipe() error {
	clear(db.InEdges)
	clear(db.OutEdges)
	clear(db.Nodes)
	nodeFile := filepath.Join(db.Path, "nodes.wal")
	edgeFile := filepath.Join(db.Path, "edges.wal")
	if err := os.Truncate(nodeFile, 0); err != nil {
		return err
	}
	if err := os.Truncate(edgeFile, 0); err != nil {
		return err
	}
	return nil
}
