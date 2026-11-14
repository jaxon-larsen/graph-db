package parser

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name        string
		input       []Token
		expected    []*ASTNode
		expectError bool
	}{
		{
			name: "basic single expression list",
			input: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "addNode"},
				{Type: TokenKeyword, Value: ":id"},
				{Type: TokenNumber, Value: "123"},
				{Type: TokenRParen, Value: ")"},
			},
			expected: []*ASTNode{
				{
					Type: NodeList,
					Children: []*ASTNode{
						{Type: NodeSymbol, Value: "addNode"},
						{Type: NodeKeyword, Value: ":id"},
						{Type: NodeNumber, Value: "123"},
					},
				},
			},
			expectError: false,
		},
		{
			name: "multiple top-level expressions with nested lists",
			input: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "dump"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "addNode"},
				{Type: TokenKeyword, Value: ":id"},
				{Type: TokenBoolean, Value: "123"},
				{Type: TokenRParen, Value: ")"},
			},
			expected: []*ASTNode{
				{
					Type:     NodeList,
					Children: []*ASTNode{{Type: NodeSymbol, Value: "dump"}},
				},
				{
					Type: NodeList,
					Children: []*ASTNode{
						{Type: NodeSymbol, Value: "addNode"},
						{Type: NodeKeyword, Value: ":id"},
						{Type: NodeBoolean, Value: "123"},
					},
				},
			},
			expectError: false,
		},
		{
			name: "error on unexpected closing parenthesis at root level",
			input: []Token{
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
		{
			name: "Unexpected EOF",
			input: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":test"},
			},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nodes, err := Parse(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected an error, but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(nodes, tc.expected) {
				t.Errorf("\nFAIL: %s\nExpected:\n%+v\nGot:\n%+v", tc.name, tc.expected, nodes)
			}
		})
	}
}
