package graph

type Node struct {
	ID    string
	Attrs map[string]any
}

type Edge struct {
	Source string
	Target string
	Rel    string
	Attrs  map[string]any
}

type GraphDB struct {
	Path     string
	Nodes    map[string]*Node
	OutEdges map[string][]*Edge
	InEdges  map[string][]*Edge
}

type DB interface {
	AddNode(id string, attrs map[string]any) error
	AddEdge(source, target, rel string, attrs map[string]any) error
	UpdNode(id string, props map[string]any, remKeys []string) error
	UpdEdge(source, target, rel string, props map[string]any, remKeys []string) error
	DelNode(id string) error
	DelEdge(source, target, rel string) error
}

func NewGraph(path string) *GraphDB {
	return &GraphDB{
		Path:     path,
		Nodes:    make(map[string]*Node),
		OutEdges: make(map[string][]*Edge),
		InEdges:  make(map[string][]*Edge),
	}
}
