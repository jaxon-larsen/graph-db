package graph

type Node struct {
	ID    string
	Props map[string]any // Node properties (like species:dog)
}

type Edge struct {
	Source string
	Target string
	Rel    string         // Relationship between nodes
	Props  map[string]any // Other properties (like weight:10)
}

type GraphDB struct {
	Path     string             // Graph filesystem path
	Nodes    map[string]*Node   // Node id:Node map
	OutEdges map[string][]*Edge // Node id:List of Edges pointing away
	InEdges  map[string][]*Edge // Node id:List of Edges pointing in
}

type DB interface {
	AddNode(id string, props map[string]any) error
	AddEdge(source, target, rel string, props map[string]any) error
	UpdNode(id string, props map[string]any, delKeys []string) error
	UpdEdge(source, target, rel string, props map[string]any, delKeys []string) error
	DelNode(id string) error
	DelEdge(source, target, rel string) error
	Compact() error
	GetNode(id string) (*Node, bool)
	GetEdge(source, target, rel string) (*Edge, bool)
	MatchNodes(source []*Node, where map[string]any) []*Node
	MatchEdges(source, target, rel string, where map[string]any) []*Edge
	Dump() ([]*Node, []*Edge)
	Neighbors(source []*Node, direction, rel string, depth int) ([]*Node, error)
	ShortestPath(from, to string) ([]*Node, error)
	Wipe() error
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
