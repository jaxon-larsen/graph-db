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

// Initializes db at path, calling Open() to reach existing files
func NewEngine(path string) (*Engine, error) {
	db, err := graph.Open(path)
	if err != nil {
		return nil, err
	}
	return &Engine{
		graphDB: db,
	}, nil
}

// Switches to a new db engine at path
func (e *Engine) use(path string) error {
	newGraph, err := graph.Open(path)
	if err != nil {
		return err
	}

	e.graphDB = newGraph
	return nil
}

// Executes instructions in a file
func (e *Engine) execute(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	err = e.RunCommands(string(data))
	return err
}

// Splits, parses, and executes a command string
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

// Allowed keywords per command
var commandKeywords = map[string][]string{
	"addNode":    {":id", ":props"},
	"addEdge":    {":from", ":to", ":rel", ":props"},
	"updNode":    {":id", ":props", ":del"},
	"updEdge":    {":from", ":to", ":rel", ":props", ":del"},
	"delNode":    {":id"},
	"delEdge":    {":from", ":to", ":rel"},
	"matchNodes": {":where"},
	"matchEdges": {":from", ":to", ":rel", ":where"},
	"getNode":    {":id"},
	"getEdge":    {":from", ":to", ":rel"},
	"path":       {":from", ":to"},
	"neighbors":  {":id", ":depth", ":direction", ":rel"},
	"query":      {},
	"use":        {":path"},
	"execute":    {":path"},
	"compact":    {},
	"dump":       {},
	"wipe":       {},
}

// Ensures correct keywords are used
func validateKeywords(ast *parser.ASTNode, allowed []string) error {
	allowedMap := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		allowedMap[k] = true
	}
	for _, child := range ast.Children {
		if child.Type == parser.NodeKeyword && !allowedMap[child.Value] {
			return fmt.Errorf("Error unexpected keyword %s", child.Value)
		}
	}
	return nil
}

// Evaluates an AST node and send its args to the correct function
func (e *Engine) RunCommand(ast *parser.ASTNode) ([]*graph.Node, []*graph.Edge, string, error) {
	if ast.Type != parser.NodeList {
		return nil, nil, "", fmt.Errorf("Error unenclosed token")
	}
	if ast.Children == nil {
		return nil, nil, "", fmt.Errorf("Error empty <command>")
	}
	if ast.Children[0].Type != parser.NodeSymbol {
		return nil, nil, "", fmt.Errorf("Error expected <command>")
	}

	cmdName := ast.Children[0].Value
	allowed, ok := commandKeywords[cmdName]
	if !ok {
		return nil, nil, "", fmt.Errorf("Error invalid <command> name %s", cmdName)
	}
	if err := validateKeywords(ast, allowed); err != nil {
		return nil, nil, "", err
	}

	switch cmdName {
	case "addNode":
		id, err := getKeyValueString(ast, ":id")
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 5 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.AddNode(id, props); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Added node [%s]", id), nil

	case "addEdge":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 9 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.AddEdge(source, target, rel, props); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Added edge %s -[%s]-> %s", source, rel, target), nil

	case "updNode":
		id, err := getKeyValueString(ast, ":id")
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props")
		if err != nil {
			return nil, nil, "", err
		}
		delKeys, err := getKeys(ast, ":del")
		if err != nil {
			return nil, nil, "", err
		}
		// Needs :props or :del
		if props == nil && delKeys == nil {
			return nil, nil, "", fmt.Errorf("Error :props or :del is required")
		}
		// Too many arguments
		if len(ast.Children) > 7 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.UpdNode(id, props, delKeys); err != nil {
			return nil, nil, "", err
		}
		node, _ := e.graphDB.GetNode(id)
		return nil, nil, fmt.Sprintf("Updated node %s", graph.FormatNode(node)), nil

	case "updEdge":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":props")
		if err != nil {
			return nil, nil, "", err
		}
		delKeys, err := getKeys(ast, ":del")
		if err != nil {
			return nil, nil, "", err
		}
		// Needs :props or :del
		if props == nil && delKeys == nil {
			return nil, nil, "", fmt.Errorf("Error :props or :del is required")
		}
		// Too many arguments
		if len(ast.Children) > 11 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.UpdEdge(source, target, rel, props, delKeys); err != nil {
			return nil, nil, "", err
		}
		edge, _ := e.graphDB.GetEdge(source, target, rel)
		return nil, nil, fmt.Sprintf("Updated edge %s", graph.FormatEdge(edge)), nil

	case "delNode":
		val, err := getKeyValueString(ast, ":id")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.DelNode(val); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Deleted node [%s]", val), nil

	case "delEdge":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 7 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.DelEdge(source, target, rel); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Deleted edge %s -[%s]-> %s", source, rel, target), nil
	case "matchNodes":
		props, err := getProps(ast, ":where")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		nodes := e.graphDB.MatchNodes(nil, props)
		return nodes, nil, graph.FormatNodeList(nodes), nil
	case "matchEdges":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		props, err := getProps(ast, ":where")
		if err != nil {
			return nil, nil, "", err
		}
		if len(ast.Children) > 9 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		edges := e.graphDB.MatchEdges(source, target, rel, props)
		return nil, edges, graph.FormatEdgeList(edges), nil

	case "getNode":
		id, err := getKeyValueString(ast, ":id")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		node, matched := e.graphDB.GetNode(id)
		if !matched {
			return []*graph.Node{}, nil, "Node not found", nil
		}

		return []*graph.Node{node}, nil, graph.FormatNode(node), nil
	case "getEdge":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		if len(ast.Children) > 7 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		edge, matched := e.graphDB.GetEdge(source, target, rel)
		if !matched {
			return nil, []*graph.Edge{}, "Edge not found", nil
		}

		return nil, []*graph.Edge{edge}, graph.FormatEdge(edge), nil
	case "path":
		source, err := getKeyValueString(ast, ":from")
		if err != nil {
			return nil, nil, "", err
		}
		target, err := getKeyValueString(ast, ":to")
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
		return nodes, nil, graph.FormatPath(nodes), nil

	case "neighbors":
		id, err := getKeyValueString(ast, ":id")
		if err != nil {
			return nil, nil, "", err
		}
		depth, err := getKeyValueInt(ast, ":depth")
		if err != nil {
			return nil, nil, "", err
		}
		direction, err := getKeyValueString(ast, ":direction")
		if err != nil {
			return nil, nil, "", err
		}
		rel, err := getKeyValueString(ast, ":rel")
		if err != nil {
			return nil, nil, "", err
		}
		// Too many arguments
		if len(ast.Children) > 9 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		node, ok := e.graphDB.GetNode(id)
		if !ok {
			return nil, nil, "", fmt.Errorf("node %s not found", id)
		}
		nodes, err := e.graphDB.Neighbors([]*graph.Node{node}, direction, rel, depth)
		if err != nil {
			return nil, nil, "", err
		}
		return nodes, nil, graph.FormatNeighbors(nodes), nil

	case "query":
		nodes, edges, err := e.query(ast)
		if err != nil {
			return nil, nil, "", err
		}
		return nodes, edges, graph.FormatResults(nodes), nil
	case "compact":
		// Too many arguments
		if len(ast.Children) > 1 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.Compact(); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, "Database compacted successfully.", nil
	case "use":
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		filepath, err := getKeyValueString(ast, ":path")
		if err != nil {
			return nil, nil, "", err
		}
		if err = e.use(filepath); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Using database at: %s", filepath), nil
	case "execute":
		// Too many arguments
		if len(ast.Children) > 3 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		filepath, err := getKeyValueString(ast, ":path")
		if err != nil {
			return nil, nil, "", err
		}
		if err := e.execute(filepath); err != nil {
			return nil, nil, "", err
		}
		return nil, nil, fmt.Sprintf("Running file %s...", filepath), nil

	case "dump":
		// Too many arguments
		if len(ast.Children) > 1 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		nodes, edges := e.graphDB.Dump()
		return nodes, edges, fmt.Sprintf("%s\n%s", graph.FormatNodeList(nodes), graph.FormatEdgeList(edges)), nil
	case "wipe":
		if len(ast.Children) > 1 {
			return nil, nil, "", fmt.Errorf("Error too many arguments")
		}
		if err := e.graphDB.Wipe(); err != nil {
			return nil, nil, "", fmt.Errorf("Destruction error ):")
		}
		return nil, nil, "DESTROYED IT ALL", nil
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

// Searches command's children for the correct keyword and returns the corresponding value
// Purpose is to make args in any order possible
func findKey(ast *parser.ASTNode, keyName string) (*parser.ASTNode, error) {
	if ast.Children == nil {
		return nil, fmt.Errorf("Error empty <command>")
	}
	for i, child := range ast.Children {
		// Is it a keyword and has the correct name?
		if child.Type == parser.NodeKeyword && child.Value == keyName {
			// Is it the last item?
			if i+1 >= len(ast.Children) {
				return nil, fmt.Errorf("Error expected %s <value>", keyName)
			}
			// Return its value
			return ast.Children[i+1], nil
		}
	}
	// Keyword not found
	return nil, nil
}

func getKeyValueString(ast *parser.ASTNode, keyName string) (string, error) {
	node, err := findKey(ast, keyName)
	if err != nil {
		return "", fmt.Errorf("Error expected %s <string>", keyName)
	}
	if node == nil {
		return "", nil
	}
	if node.Type != parser.NodeString {
		return "", fmt.Errorf("Error expected <string>")
	}
	return node.Value, nil
}

func getKeyValueInt(ast *parser.ASTNode, keyName string) (int, error) {
	node, err := findKey(ast, keyName)
	if err != nil {
		return 0, fmt.Errorf("Error expected %s <int>", keyName)
	}
	if node == nil {
		return 0, nil
	}
	if node.Type != parser.NodeNumber {
		return 0, fmt.Errorf("Error expected <int>")
	}
	if n, err := strconv.Atoi(node.Value); err == nil {
		return n, nil
	}
	return 0, fmt.Errorf("Error expected <int>")
}

func getProps(ast *parser.ASTNode, keyName string) (map[string]any, error) {
	node, err := findKey(ast, keyName)
	if err != nil {
		return nil, fmt.Errorf("Error expected <props>")
	}
	if node == nil {
		return nil, nil
	}
	if node.Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected (<props>)")
	}
	if node.Children == nil {
		return nil, fmt.Errorf("Error empty (<props>)")
	}

	props := map[string]any{}
	for i := 0; i < len(node.Children); i += 2 {
		key := node.Children[i]
		if key.Type != parser.NodeKeyword {

			return nil, fmt.Errorf("Error expected <key>")
		}

		if i+1 >= len(node.Children) {
			return nil, fmt.Errorf("Error expected <key> <value>")
		}
		value := node.Children[i+1]

		k := strings.TrimPrefix(key.Value, ":")
		if _, exists := props[k]; exists {
			return nil, fmt.Errorf("Error duplicate <key> %s", key.Value)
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
	}
	return props, nil
}

func getKeys(ast *parser.ASTNode, keyName string) ([]string, error) {
	keysNode, err := findKey(ast, keyName)
	if err != nil {
		return nil, fmt.Errorf("Error expected (<keys>)")
	}
	if keysNode == nil {
		return nil, nil
	}
	if keysNode.Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected (<keys>)")
	}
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

// Remove duplicate nodes in between (query) steps
func deduplicateNodes(nodes []*graph.Node) []*graph.Node {
	seen := make(map[string]bool, len(nodes))
	result := make([]*graph.Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil && !seen[n.ID] {
			seen[n.ID] = true
			result = append(result, n)
		}
	}
	return result
}

// Run a query pipeline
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

	nodes = deduplicateNodes(nodes)
	if len(nodes) == 0 {
		return []*graph.Node{}, nil, nil
	}

	for i := 2; i < len(ast.Children); i++ {
		// Process
		modifier := ast.Children[i]

		if modifier.Type != parser.NodeList || len(modifier.Children) == 0 {
			return nil, nil, fmt.Errorf("Error expected <modifier command> in <query command>")
		}

		switch modifier.Children[0].Value {
		case "matchNodes":
			if err := validateKeywords(modifier, []string{":where"}); err != nil {
				return nil, nil, err
			}
			if len(modifier.Children) > 3 {
				return nil, nil, fmt.Errorf("Error too many arguments")
			}
			props, err := getProps(modifier, ":where")
			if err != nil {
				return nil, nil, err
			}
			nodes = e.graphDB.MatchNodes(nodes, props)
		case "neighbors":
			if err := validateKeywords(modifier, []string{":depth", ":direction", ":rel"}); err != nil {
				return nil, nil, err
			}
			if len(modifier.Children) > 7 {
				return nil, nil, fmt.Errorf("Error too many arguments")
			}
			depth := 1
			direction := "both"
			rel := ""
			if d, err := getKeyValueInt(modifier, ":depth"); err != nil {
				return nil, nil, err
			} else if d > 0 {
				depth = d
			}
			if dir, err := getKeyValueString(modifier, ":direction"); err != nil {
				return nil, nil, err
			} else if dir != "" {
				direction = dir
			}
			if r, err := getKeyValueString(modifier, ":rel"); err != nil {
				return nil, nil, err
			} else if r != "" {
				rel = r
			}
			var err error
			nodes, err = e.graphDB.Neighbors(nodes, direction, rel, depth)
			if err != nil {
				return nil, nil, err
			}
		default:
			return nil, nil, fmt.Errorf("Error invalid <modifier command> %s", modifier.Children[0].Value)
		}
		nodes = deduplicateNodes(nodes)
		if len(nodes) == 0 {
			return []*graph.Node{}, nil, nil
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
