package graph

var _ DB = (*GraphDB)(nil)

func (db *GraphDB) AddNode(id string, attrs map[string]any) error {
	return nil
}

func (db *GraphDB) AddEdge(source, target, rel string, attrs map[string]any) error {
	return nil
}

func (db *GraphDB) UpdNode(id string, props map[string]any, remKeys []string) error {
	return nil
}

func (db *GraphDB) UpdEdge(source, target, rel string, props map[string]any, remKeys []string) error {
	return nil
}

func (db *GraphDB) DelNode(id string) error {
	return nil
}

func (db *GraphDB) DelEdge(source, target, rel string) error {
	return nil
}
