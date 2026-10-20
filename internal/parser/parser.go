package parser

import "fmt"

func parse(tokens []Token) ([]*Node, error) {
	var commands []*Node

	index := 0
	for index < len(tokens) {
		node, error := parseExpression(tokens, &index)
		if error != nil {
			return nil, error
		}
		commands = append(commands, node)
	}

	return commands, nil
}

func parseExpression(tokens []Token, index *int) (*Node, error) {
	token := tokens[*index]

	if token.Type == TokenLParen {
		*index++ // Consume '('

		node := &Node{Type: NodeList}

		for *index < len(tokens) && tokens[*index].Type != TokenRParen {
			child, error := parseExpression(tokens, index)
			if error != nil {
				return nil, error
			}
			node.Children = append(node.Children, child)
		}

		if *index >= len(tokens) {
			return nil, fmt.Errorf("Error Unexpected EOF")
		}

		*index++ // Consume ')'
		return node, nil
	}

	if token.Type == TokenRParen {
		*index++
		// every left paren should consume its matching right paren, so any left over is an error
		return nil, fmt.Errorf("Error unexpected token ')' without matching '('")
	}

	if token.Type == TokenSymbol {
		*index++
		return &Node{Type: NodeSymbol, Value: token.Value}, nil
	}

	if token.Type == TokenKeyword {
		*index++
		return &Node{Type: NodeKeyword, Value: token.Value}, nil
	}

	if token.Type == TokenString {
		*index++
		return &Node{Type: NodeString, Value: token.Value}, nil
	}

	if token.Type == TokenNumber {
		*index++
		return &Node{Type: NodeNumber, Value: token.Value}, nil
	}

	if token.Type == TokenBoolean {
		*index++
		return &Node{Type: NodeBoolean, Value: token.Value}, nil
	}

	return nil, fmt.Errorf("Error invalid token passed to parser")
}
