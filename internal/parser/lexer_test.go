package parser

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    []Token
		expectError bool
	}{
		{
			name:  "Basic command",
			input: "(createNode :id 123)",
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "createNode"},
				{Type: TokenKeyword, Value: ":id"},
				{Type: TokenNumber, Value: "123"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: false,
		},
		{
			name: "Query command",
			input: `(query
    (matchNodes :where (:key "val"))
    (filter :where (:key "val"))
    (return :props (:key))
)`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "query"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":key"},
				{Type: TokenString, Value: "val"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "filter"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":key"},
				{Type: TokenString, Value: "val"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "return"},
				{Type: TokenKeyword, Value: ":props"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":key"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: false,
		},
		{
			name:  "TokenString escape test",
			input: `(matchNodes :where (:name "Alice\nSmith" :age 30))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":name"},
				{Type: TokenString, Value: "Alice\nSmith"},
				{Type: TokenKeyword, Value: ":age"},
				{Type: TokenNumber, Value: "30"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: false,
		},
		{
			name:  "TokenString bad escape test",
			input: `(matchNodes :where (:name "Alice\wSmith" :age 30))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":name"},
				{Type: TokenString, Value: `Alice\wSmith`},
				{Type: TokenKeyword, Value: ":age"},
				{Type: TokenNumber, Value: "30"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
		{
			name:  "TokenString incomplete escape test",
			input: `(matchNodes :where (:name "Alice\nSmith\" :age 30))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":name"},
				{Type: TokenString, Value: `Alice\nSmith\`},
				{Type: TokenKeyword, Value: ":age"},
				{Type: TokenNumber, Value: "30"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
		{
			name:  "TokenString EOL test",
			input: `(matchNodes :where (:name "Alice :age 30))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":name"},
				{Type: TokenString, Value: `Alice`},
				{Type: TokenKeyword, Value: ":age"},
				{Type: TokenNumber, Value: "30"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
		{
			name:  "TokenNumber test",
			input: `(matchNodes :where (:TokenNumber -0.37))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":TokenNumber"},
				{Type: TokenNumber, Value: "-0.37"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: false,
		},
		{
			name:  "TokenNumber test bad .",
			input: `(matchNodes :where (:TokenNumber -.37))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":TokenNumber"},
				{Type: TokenNumber, Value: "-.37"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
		{
			name:  "TokenNumber test too many dots",
			input: `(matchNodes :where (:TokenNumber -0.3.7))`,
			expected: []Token{
				{Type: TokenLParen, Value: "("},
				{Type: TokenSymbol, Value: "matchNodes"},
				{Type: TokenKeyword, Value: ":where"},
				{Type: TokenLParen, Value: "("},
				{Type: TokenKeyword, Value: ":TokenNumber"},
				{Type: TokenNumber, Value: "-0.3.7"},
				{Type: TokenRParen, Value: ")"},
				{Type: TokenRParen, Value: ")"},
			},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := Tokenize(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected an error for input %q, but got nil", tc.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}

			if !reflect.DeepEqual(tokens, tc.expected) {
				t.Errorf("\nFAIL: %s\nExpected:\n%+v\nGot:\n%+v", tc.name, tc.expected, tokens)
			}
		})
	}
}
