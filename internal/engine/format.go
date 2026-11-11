package engine

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jaxon-larsen/graph_db/internal/graph"
)

// Formats a single node: [Bob] {"hair":"brown"}
func FormatNode(n *graph.Node) string {
	if n == nil {
		return "No node found"
	}
	bytes, _ := json.Marshal(n.Props)
	return fmt.Sprintf("[%s] %s", n.ID, string(bytes))
}

// Formats a single edge: Bob -[Hatred]-> Alice {"weight":999}
func FormatEdge(e *graph.Edge) string {
	if e == nil {
		return "No edge found"
	}
	bytes, _ := json.Marshal(e.Props)
	return fmt.Sprintf("%s -[%s]-> %s %s", e.Source, e.Rel, e.Target, string(bytes))
}

// Formats a slist of nodes: Nodes (2):\n  [Bob] ...\n  [Alice] ...
func FormatNodeList(nodes []*graph.Node) string {
	if len(nodes) == 0 {
		return "Nodes (0)"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Nodes (%d):", len(nodes))
	for _, n := range nodes {
		fmt.Fprintf(&sb, "\n  %s", FormatNode(n))
	}
	return sb.String()
}

// Formats a list of edges with a header: Edges (2):\n  Bob -[Hatred]-> Alice {"weight":999}\n...
func FormatEdgeList(edges []*graph.Edge) string {
	if len(edges) == 0 {
		return "Edges (0)"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Edges (%d):", len(edges))
	for _, e := range edges {
		fmt.Fprintf(&sb, "\n  %s", FormatEdge(e))
	}
	return sb.String()
}

// Formats a path: Path (n hops):\n[Bob] -> [Alice] -> [Charlie]
func FormatPath(nodes []*graph.Node) string {
	if len(nodes) == 0 {
		return "No path found"
	}
	ids := make([]string, len(nodes))
	for i, n := range nodes {
		ids[i] = fmt.Sprintf("[%s]", n.ID)
	}
	return fmt.Sprintf("Path (%d hops):\n  %s", len(nodes)-1, strings.Join(ids, " -> "))
}
