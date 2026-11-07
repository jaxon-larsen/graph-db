package graph

type Node struct {
	ID    string
	Attrs map[string]any // Node attributes (like species:dog)
}

type Edge struct {
	Source string
	Target string
	Rel    string         // Relationship between nodes
	Attrs  map[string]any // Other attributes (like weight:10)
}

type GraphDB struct {
	Path     string             // Graph filesystem path
	Nodes    map[string]*Node   // Node id:Node map
	OutEdges map[string][]*Edge // Node id:List of Edges pointing away
	InEdges  map[string][]*Edge // Node id:List of Edges pointing in
}

type DB interface {
	AddNode(id string, attrs map[string]any) error
	AddEdge(source, target, rel string, attrs map[string]any) error
	UpdNode(id string, props map[string]any, delKeys []string) error
	UpdEdge(source, target, rel string, props map[string]any, delKeys []string) error
	DelNode(id string) error
	DelEdge(source, target, rel string) error
	Compact() error
	GetNode(id string) (*Node, bool)
	MatchNodes(where map[string]any) []*Node
	Dump() ([]*Node, []*Edge)
	Neighbors(id string, depth int) ([]*Node, []*Edge, error)
	ShortestPath(from, to string) ([]*Node, error)
}

// Creates a new GraphDB
func NewGraph(path string) *GraphDB {
	return &GraphDB{
		Path:     path,
		Nodes:    make(map[string]*Node),
		OutEdges: make(map[string][]*Edge),
		InEdges:  make(map[string][]*Edge),
	}
}
