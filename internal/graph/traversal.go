func GetNode(id string) {
	n, ok := db.Nodes[id]
	return n, ok
}

func MatchNodes(where map[string]any) []*Node {
	return nil
}

func Dump() ([]*Node, []*Edge) {
	return nil
}

func Neighbors(id string, depth int) ([]*Node, []*Edge, error) {
	return nil
}

func ShortestPath(from, to string) ([]*Node, error) {
	return nil
}