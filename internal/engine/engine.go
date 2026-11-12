package engine

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/jaxon-larsen/graph_db/internal/graph"
	"github.com/jaxon-larsen/graph_db/internal/parser"
)

type Engine struct {
	graphDB *graph.GraphDB
}

func NewEngine(path string) *Engine {
	db, err := graph.Open(path)
	if err != nil {
		_ = os.MkdirAll(path, 0755)
		db = graph.NewGraph(path)
	}
	return &Engine{
		graphDB: db,
	}
}

func (e *Engine) use(path string) error {
	newGraph, err := graph.Open(path)
	if err != nil {
		return err
	}
func (e *Engine) use(path string) error {
	newGraph, err := graph.Open(path)
	if err != nil {
		return err
	}

	e.graphDB = newGraph
	return nil
	return nil
}

func (e *Engine) execute(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	err = e.RunCommands(string(data))
	return err
}

func (e *Engine) ProcessCommand(command string) ([]*graph.Node, []*graph.Edge, string, error) {
	tokens, err := parser.Tokenize(command)
	if err != nil {
		return nil, nil, "", err
	}

	astList, err := parser.Parse(tokens)
	if err != nil {
		return nil, nil, "", err
	}

	if len(astList) == 0 {
		return nil, nil, "", fmt.Errorf("Expected [<command>...]")
	}

	if len(astList) != 1 {
		return nil, nil, "", fmt.Errorf("Expected 1 <command> got %d", len(astList))
	}

	return e.RunCommand(astList[0])
}

func (e *Engine) RunCommand(ast *parser.ASTNode) ([]*graph.Node, []*graph.Edge, string, error) {
	if ast.Type != parser.NodeList {
		return nil, nil, "", fmt.Errorf("Error unenclosed token")
	}

	if ast.Children == nil {
		return nil, nil, "", fmt.Errorf("Error empty <command>")
	}

	// Iterate through the parts of the command
	index := 1 // skip the command name

	if ast.Children[0].Type != parser.NodeSymbol {
		return nil, nil, "", fmt.Errorf("Error expected <command>")
	}

	switch ast.Children[0].Value {
	case "addNode":
		id, err := getKeyValueString(ast, ":id", &index)
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 5 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		return nil, nil, "Successfully added node", e.graphDB.AddNode(id, props)

	case "addEdge":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 9 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		return nil, nil, "Successfully added edge", e.graphDB.AddEdge(source, target, rel, props)

	case "updNode":
		id, err := getKeyValueString(ast, ":id", &index)
		if err != nil {
			return nil, nil, "", err
		}
		attrs, err := getProps(ast, ":props", &index)
		if err != nil && err.Error() != "Error expected (<props>)" {
			return nil, nil, "", err
		}
		delKeys, err := getKeys(ast, ":del", &index)
		if err != nil && err.Error() != "Error expected (<keys>)" {
			return nil, nil, "", err
		}
		// Needs :props or :del
		if attrs == nil && delKeys == nil {
			return nil, nil, "", fmt.Errorf("Error :props or :del is required")
		}
		// Too many arguments
		if len(ast.Children) > 7 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		return nil, nil, "Successfully updated node", e.graphDB.UpdNode(id, attrs, delKeys)

	case "updEdge":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props", &index)
		if err != nil && err.Error() != "Error expected props" {
			return nil, nil, "", err
		}
		delKeys, err := getKeys(ast, ":del", &index)
		if err != nil && err.Error() != "Error expected (<keys>)" {
			return nil, nil, "", err
		}
		// Needs :props or :del
		if props == nil && delKeys == nil {
			return nil, nil, "", fmt.Errorf(":props or :del is required")
		}
		// Too many arguments
		if len(ast.Children) > 11 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}

		return nil, nil, "Successfully updated edge", e.graphDB.UpdEdge(source, target, rel, props, delKeys)

	case "delNode":
		val, err := getKeyValueString(ast, ":id", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}

		return nil, nil, "Successfully deleted node", e.graphDB.DelNode(val)

	case "delEdge":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 7 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}

		return nil, nil, "Successfully deleted edge", e.graphDB.DelEdge(source, target, rel)
	case "matchNodes":
		props, err := getProps(ast, ":where", &index)
		if err != nil && err.Error() != "Error expected (<props>)" {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		nodes := e.graphDB.MatchNodes(nil, props)
		return nodes, nil, FormatNodeList(nodes), nil
		nodes := e.graphDB.MatchNodes(nil, attrs)
		return nodes, nil, "", nil
	case "matchEdges":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil && err.Error() != "Error expected :from <string>" {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil && err.Error() != "Error expected :to <string>" {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil && err.Error() != "Error expected :rel <string>" {
			return nil, nil, "", err
		}
		attrs, err := getProps(ast, ":where", &index)
		if err != nil && err.Error() != "Error expected (<props>)" {
			return nil, nil, "", err
		}
		edges := e.graphDB.MatchEdges(source, target, rel, attrs)
		return nil, edges, "", nil

	case "getNode":
		id, err := getKeyValueString(ast, ":id", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		node, matched := e.graphDB.GetNode(id)
		if !matched {
			return nil, nil, "Node not found", nil
		if !matched {
			return []*graph.Node{}, nil, "", nil
		} 

		return []*graph.Node{node}, nil, "", nil
	case "getEdge":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil {
			return nil, nil, "", err
		}
		edge, matched := e.graphDB.GetEdge(source, target, rel)
		if !matched {
			return nil, []*graph.Edge{}, "", nil
		}

		return []*graph.Node{node}, nil, FormatNode(node), err
	case "path":
		source, err := getKeyValueString(ast, ":from", &index)
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to", &index)
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 5 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		nodes, err := e.graphDB.ShortestPath(source, target)
		if err != nil {
			return nil, nil, "", err
		}
		return nodes, nil, FormatPath(nodes), err

	case "neighbors":
		id, err := getKeyValueString(ast, ":id", &index)
		if err != nil {
			return nil, nil, "", err
		}
		depth, err := getKeyValueInt(ast, ":depth", &index)
		if err != nil && err.Error() != "Error expected :depth <int>" {
			return nil, nil, "", err
		}
		direction, err := getKeyValueString(ast, ":direction", &index)
		if err != nil && err.Error() != "Error expected :direction <string>" {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel", &index)
		if err != nil && err.Error() != "Error expected :rel <string>" {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 9 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		// NOTE: We need to parse :direction and :rel
		nodes, err := e.graphDB.Neighbors(id, "both", "", depth)
		return nodes, nil, fmt.Sprintf("Matched %d nodes", len(nodes)), err

	case "query":
		nodes, edges, err := e.query(ast)

		return nodes, edges, "", err
	case "compact":
		// Too many arguments
		if len(ast.Children) > 1 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		return nil, nil, "Compacted db", e.graphDB.Compact()
	case "use":
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		filepath, err := getKeyValueString(ast, ":path", &index)
		if err != nil {
			return nil, nil, "", err
		}
		if err = e.use(filepath); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Using database %s", filepath), nil
	case "execute":
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		filepath, err := getKeyValueString(ast, ":path", &index)
		if err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Running file %s...", filepath), e.execute(filepath)

	case "dump":
		// Too many arguments
		if len(ast.Children) > 1 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		nodes, edges := e.graphDB.Dump()
		return nodes, nil, fmt.Sprintf("%s\n%s", FormatNodeList(nodes), FormatEdgeList(edges)), nil
	default:
		return nil, nil, "", fmt.Errorf("Error invalid <command> name %s", ast.Children[0].Value)
	}
}

func (e *Engine) RunCommands(command string) error {
	tokens, err := parser.Tokenize(command)
	if err != nil {
		return err
	}
	astList, err := parser.Parse(tokens)
	if err != nil {
		return err
	}

	if len(astList) == 0 {
		return fmt.Errorf("Expected [<command>...]")
	}

	for _, ast := range astList {
		_, _, _, err := e.RunCommand(ast)
		if err != nil {
			return err
		}
	}
	return nil
}

// TODO: getEdge and matchEdges

func getKeyValueString(ast *parser.ASTNode, keyName string, index *int) (string, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return "", fmt.Errorf("Error empty <command>")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 >= len(ast.Children) {
		return "", fmt.Errorf("Error expected %s <string>", keyName)
	}

	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return "", fmt.Errorf("Error expected %s <string>", keyName)
	}

	if ast.Children[*index+1].Type != parser.NodeString {
		return "", fmt.Errorf("Error expected <string>")
	}
	value := ast.Children[*index+1].Value
	// Move the index past the key value pair
	*index += 2
	return value, nil
}

func getKeyValueInt(ast *parser.ASTNode, keyName string, index *int) (int, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return 0, fmt.Errorf("Error empty <command>")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 >= len(ast.Children) {
		return 0, fmt.Errorf("Error expected %s <int>", keyName)
	}

	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return 0, fmt.Errorf("Error expected %s <int>", keyName)
	}

	if ast.Children[*index+1].Type != parser.NodeNumber {
		return 0, fmt.Errorf("Error expected <int>")
	}
	value := ast.Children[*index+1].Value

	// Move the index past the key value pair
	*index += 2

	if n, err := strconv.Atoi(value); err == nil {
		return n, nil
	}
	return 0, fmt.Errorf("Error expected <int>")
}

func getProps(ast *parser.ASTNode, KeyName string, index *int) (map[string]any, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return nil, fmt.Errorf("Error empty <command>")
	}

	// No attrs
	if *index == len(ast.Children) {
		return nil, nil
	}

	// Make sure there are at least 2 more nodes
	if *index+1 >= len(ast.Children) {
		return nil, fmt.Errorf("Error expected (<props>)")
	}

	// Make sure there is a keyword called :props
	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != KeyName {
		return nil, fmt.Errorf("Error expected (<props>)")
	}

	// Make sure there is a NodeList
	if ast.Children[*index+1].Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected (<props>)")
	}

	props := map[string]any{}

	propNode := ast.Children[*index+1]
	// Move past :props and (<props>)
	*index += 2

	if propNode.Children == nil {
		return nil, fmt.Errorf("Error empty (<props>)")
	}

	propIndex := 0
	for propIndex < len(propNode.Children) {
		key := propNode.Children[propIndex]

		if key.Type != parser.NodeKeyword {

			return nil, fmt.Errorf("Error expected <key>")
		}

		propIndex++

		if propIndex >= len(propNode.Children) {
			return nil, fmt.Errorf("Error expected <key> <value>")
		}
		value := propNode.Children[propIndex]

		k := strings.TrimPrefix(key.Value, ":")
		if _, exists := props[k]; exists {
			return nil, fmt.Errorf("Error duplicate key %s", key.Value)
		}

		switch value.Type {
		case parser.NodeString:
			props[k] = value.Value
		case parser.NodeNumber:
			if i, err := getNumber(value.Value); err == nil {
				props[k] = i
			} else {
				return nil, err
			}
		case parser.NodeBoolean:
			switch value.Value {
			case "true":
				props[k] = true
			case "false":
				props[k] = false
			default:
				return nil, fmt.Errorf("Error invalid boolean value")
			}
		default:
			return nil, fmt.Errorf("Error expected <value>")
		}

		propIndex++
	}

	*index += 2

	return props, nil
}

func getKeys(ast *parser.ASTNode, keyName string, index *int) ([]string, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return nil, fmt.Errorf("Error empty <command>")
	}

	// No keys
	if *index == len(ast.Children) {
		return nil, nil
	}

	// Make sure there are at least 2 more nodes
	if *index+1 > len(ast.Children) {
		return nil, fmt.Errorf("Error expected (<keys>)")
	}

	// Make sure there is a keyword called :keys
	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return nil, fmt.Errorf("Error expected (<keys>)")
	}

	// Make sure there is a NodeList
	if ast.Children[*index+1].Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected (<keys>)")
	}

	keysNode := ast.Children[*index+1]
	// Move past :keys and (<keys>)
	*index += 2

	if keysNode.Children == nil {
		return nil, fmt.Errorf("Error empty (<keys>)")
	}

	var keys []string
	for _, key := range keysNode.Children {
		if key.Type != parser.NodeKeyword {
			return nil, fmt.Errorf("Error expected <key>")
		}

		keys = append(keys, strings.TrimPrefix(key.Value, ":"))
	}

	return keys, nil
}

func (e *Engine) query(ast *parser.ASTNode) ([]*graph.Node, []*graph.Edge, error) {
	if ast.Type != parser.NodeList {
		return nil, nil, fmt.Errorf("Error unenclosed token")
	}
	// Make sure the command is not empty
	if ast.Children == nil {
		return nil, nil, fmt.Errorf("Error empty <command>")
	}

	// Make sure there are enough arguments
	if len(ast.Children) < 2 {
		return nil, nil, fmt.Errorf("Error <query command> needs at least one <match command>")
	}

	// get the initial query
	nodes := []*graph.Node{}

	match := ast.Children[1]

	if match.Type != parser.NodeList || match.Children == nil {
		return nil, nil, fmt.Errorf("Error expected <match command> in <query command>")
	}

	if slices.Contains([]string{"getNode", "matchNodes", "path", "neighbors"}, match.Children[0].Value) {
		newNodes, _, _, err := e.RunCommand(match)
		if err != nil {
			return nil, nil, err
		}
		nodes = newNodes
	} else {
		return nil, nil, fmt.Errorf("Error expected <match command> in <query command>")
	}

	for i := 2; i < len(ast.Children); i++ {
		// Proccess
		modifier := ast.Children[i]

		if modifier.Type != parser.NodeList || match.Children == nil {
			return nil, nil, fmt.Errorf("Error expected <modifier command> in <query command>")
		}

		index := 1
		switch modifier.Children[0].Value {
		case "matchNodes":
			if len(modifier.Children) > 3 {
				return nil, nil, fmt.Errorf("Error too many arguments")
			}
			attrs, err := getProps(modifier, ":where", &index)
			if err != nil {
				return nil, nil, err
			}
			nodes = e.graphDB.MatchNodes(nodes, attrs)
		case "neighbors":
			//todo
		default:
			return nil, nil, fmt.Errorf("Error invalid <modifier command> %s", modifier.Value)
		}
	}
	return nodes, nil, nil
}

func getNumber(s string) (any, error) {
	if i, err := strconv.Atoi(s); err == nil {
		return i, nil
	}

	if i, err := strconv.ParseFloat(s, 64); err == nil {
		return i, nil
	}

	return nil, fmt.Errorf("Error unable to parse <number>")
}
