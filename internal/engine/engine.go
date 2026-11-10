package engine

import (
	"fmt"
	"strconv"

	"github.com/jaxon-larsen/graph_db/internal/graph"
	"github.com/jaxon-larsen/graph_db/internal/parser"
)

var graphDB graph.GraphDB


func RunCommand(command string) error {
	tokens, err := parser.Tokenize(command)
	if err != nil {
		return err
	}

	astList, err := parser.Parse(tokens)
	if err != nil {
		return err
	}

	for _, ast := range astList {
		if ast.Type != parser.NodeList {
			return fmt.Errorf("Error unenclosed token")
		}

		if ast.Children == nil {
			return fmt.Errorf("Error empty command")
		}

		// Iterate through the parts of the command
		index := 1 // skip the command name

		if ast.Children[0].Type != parser.NodeSymbol {
			return fmt.Errorf("Error expected command name")
		}

		switch ast.Children[0].Value {
		case "addNode":
			id, err := getKeyValueString(ast, ":id", &index)
			if err != nil {
				return err
			}
			attrs, err := getProps(ast, ":props", &index)
			if err != nil {
				return err
			}

			return graphDB.AddNode(id, attrs)

		case "addEdge":
			source, err := getKeyValueString(ast, ":from", &index)
			if err != nil {
				return err
			}
			target, err := getKeyValueString(ast, ":to", &index)
			if err != nil {
				return err
			}
			rel, err := getKeyValueString(ast, ":rel", &index)
			if err != nil {
				return err
			}
			attrs, err := getProps(ast, ":props", &index)
			if err != nil {
				return err
			}
			return graphDB.AddEdge(source, target, rel, attrs)

		case "updNode":
			id, err := getKeyValueString(ast, ":from", &index)
			if err != nil {
				return err
			}
			props, err := getProps(ast, ":props", &index)
			if err != nil {
				return err
			}
			remKeys, err := getKeys(ast, "rem", &index)
			if err != nil {
				return err
			}
			return graphDB.UpdNode(id, props, remKeys)

		case "updEdge":
			source, err := getKeyValueString(ast, ":from", &index)
			if err != nil {
				return err
			}
			target, err := getKeyValueString(ast, ":to", &index)
			if err != nil {
				return err
			}
			rel, err := getKeyValueString(ast, ":rel", &index)
			if err != nil {
				return err
			}
			attrs, err := getProps(ast, ":props", &index)
			if err != nil {
				return err
			}
			keyset, err := getKeys(ast, ":rem", &index)
			if err != nil {
				return err
			}

			return graphDB.UpdEdge(source, target, rel, attrs, keyset)

		case "delNode":
			val, err := getKeyValueString(ast, "id", &index)
			if err == nil {
				return err
			}

			return graphDB.DelNode(val)

		case "delEdge":
			source, err := getKeyValueString(ast, ":from", &index)
			if err != nil {
				return err
			}
			target, err := getKeyValueString(ast, ":to", &index)
			if err != nil {
				return err
			}
			rel, err := getKeyValueString(ast, ":rel", &index)
			if err != nil {
				return err
			}

			return graphDB.DelEdge(source, target, rel)
		case "matchNodes":
			// attrs, err := getProps(ast, ":where", &index)
			// if err != nil {
			// 	return err
			// }

			// graphDB.MatchNodes(attrs)
		case "getNode":
			// id, err := getKeyValueString(ast, ":id", &index)
			// if err != nil {
			// 	return err
			// }

			// graphDB.GetNode(id)
		case "path":
			// source, err := getKeyValueString(ast, ":from", &index)
			// if err != nil {
			// 	return err
			// }
			// target, err := getKeyValueString(ast, ":to", &index)
			// if err != nil {
			// 	return err
			// }
			// graphDB.Path(source, target)
		case "neighbors":
			// id, err := getKeyValueString(ast, ":id", &index)
			// if err != nil {
			// 	return err
			// }
			// depth, err := getKeyValueInt(ast, ":depth", &index)
			// if err != nil {
			// 	return err
			// }
			// graphDB.Neighbors(id, depth)

		case "query":
			// TODO
		case "compact":
			// graphDB.Compact()
		case "use":
			// filepath, err := getKeyValueString(ast, ":path", &index)
			// if err != nil {
			// 	return err
			// }
			// return graphDB.Use(filepath)
		case "execute":
			// filepath, err := getKeyValueString(ast, ":path", &index)
			// if err != nil {
			// 	return err
			// }
			// return graphDB.Execute(filepath)

		case "dump":
			// graphDB.Dump()
		case "help":
			// Implemented in REPL
		case "exit":
			// Implemented in REPL
		default:
			return fmt.Errorf("Error invalid command name")

		}
	}

	return nil
}

func getKeyValueString(ast *parser.ASTNode, keyName string, index *int) (string, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return "", fmt.Errorf("Error empty command")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 > len(ast.Children) {
		return "", fmt.Errorf("Error expected identifier")
	}

	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return "", fmt.Errorf("Error expected %s <string>", keyName)
	}

	if ast.Children[*index+1].Type != parser.NodeString {
		return "", fmt.Errorf("Error expected string")
	}

	// Move the index past the key value pair
	*index += 2
	return ast.Children[*index+1].Value, nil
}

func getKeyValueInt(ast *parser.ASTNode, keyName string, index *int) (int, error) {
// Make sure the command is not empty
	if ast.Children == nil {
		return 0, fmt.Errorf("Error empty command")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 > len(ast.Children) {
		return 0, fmt.Errorf("Error expected identifier")
	}

	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return 0, fmt.Errorf("Error expected %s <string>", keyName)
	}

	if ast.Children[*index+1].Type != parser.NodeNumber {
		return 0, fmt.Errorf("Error expected string")
	}

	// Move the index past the key value pair
	*index += 2

	if n, err := strconv.Atoi(ast.Children[*index+1].Value); err == nil {
		return n, nil
	}
	return 0, fmt.Errorf("Error expected int")
}

func getProps(ast *parser.ASTNode, KeyName string, index *int) (map[string]any, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return nil, fmt.Errorf("Error empty command")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 > len(ast.Children) {
		return nil, fmt.Errorf("Error expected props")
	}

	// Make sure there is a keyword called :props
	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != KeyName {
		return nil, fmt.Errorf("Error expected props")
	}

	// Make sure there is a NodeList
	if ast.Children[*index+1].Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected props")
	}

	attrs := map[string]any{}

	propNode := ast.Children[*index+1]
	// Move past :props and (<props>)
	*index += 2

	if propNode.Children == nil {
		return nil, fmt.Errorf("Error empty props")
	}

	propIndex := 0
	for propIndex < len(propNode.Children) {
		key := propNode.Children[propIndex]

		if key.Type != parser.NodeKeyword {

			return nil, fmt.Errorf("Error expected keyword")
		}

		propIndex++

		if propIndex >= len(propNode.Children) {
			return nil, fmt.Errorf("Error expected value to match key")
		}
		value := propNode.Children[propIndex]

		switch value.Type {
		case parser.NodeString:
			if _, exists := attrs[key.Value]; exists {
				return nil, fmt.Errorf("Error duplicate key %s", key.Value)
			}
			attrs[key.Value] = value.Value
		case parser.NodeNumber:
			if _, exists := attrs[key.Value]; exists {
				return nil, fmt.Errorf("Error duplicate key %s", key.Value)
			}
			if i, err := getNumber(value.Value); err == nil {
				attrs[key.Value] = i
			} else {
				return nil, err
			}
		case parser.NodeBoolean:
			if _, exists := attrs[key.Value]; exists {
				return nil, fmt.Errorf("Error duplicate key %s", key.Value)
			}
			switch value.Value {
			case "true":
				attrs[key.Value] = true
			case "false":
				attrs[key.Value] = false
			default:
				return nil, fmt.Errorf("Error invalid boolean")
			}
		default:
			return nil, fmt.Errorf("Error expected value")
		}

		propIndex++
	}

	*index += 2

	return attrs, nil
}

func getKeys(ast *parser.ASTNode, keyName string, index *int) ([]string, error) {
	// Make sure the command is not empty
	if ast.Children == nil {
		return nil, fmt.Errorf("Error empty command")
	}

	// Make sure there are at least 2 more nodes
	if *index+1 > len(ast.Children) {
		return nil, fmt.Errorf("Error expected keys")
	}

	// Make sure there is a keyword called :keys
	if ast.Children[*index].Type != parser.NodeKeyword || ast.Children[*index].Value != keyName {
		return nil, fmt.Errorf("Error expected keys")
	}

	// Make sure there is a NodeList
	if ast.Children[*index+1].Type != parser.NodeList {
		return nil, fmt.Errorf("Error expected keys")
	}

	keysNode := ast.Children[*index+1]
	// Move past :keys and (<keys>)
	*index += 2

	if keysNode.Children == nil {
		return nil, fmt.Errorf("Error empty keys")
	}

	var keys []string
	for _, key := range keysNode.Children {
		if key.Type != parser.NodeKeyword {
			return nil, fmt.Errorf("Error expected key")
		}

		keys = append(keys, key.Value)

	}

	return keys, nil
}

func getNumber(s string) (any, error) {
	if i, err := strconv.Atoi(s); err == nil {
		return i, nil
	}

	if i, err := strconv.ParseFloat(s, 64); err == nil {
		return i, nil
	}

	return nil, fmt.Errorf("Error unable to parse number")
}
