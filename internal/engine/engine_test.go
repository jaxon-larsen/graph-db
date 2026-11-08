package engine // or your package name

import (
	"reflect"
	"testing"

	"github.com/jaxon-larsen/graph_db/internal/parser"
)

func TestRunCommand(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		expected error
	}{
		{
			name:     "addNode",
			command:  `(addNode :id "1" :props (:test 4 :testing "car"))`,
			expected: nil,
		},
		{
			name:     "addEdge",
			command:  `(addEdge :from "1" :to "2" :rel "friend" :props (:test 4 :testing false))`,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RunCommand(tt.command)

			if err != tt.expected {
				t.Fatalf("RunCommand(%s) error = %v", tt.command, err)
			}
		})
	}
}

func TestGetProps(t *testing.T) {
	tests := []struct {
		name        string
		ast         *parser.ASTNode
		wantAttrs   map[string]any
		expectError bool
	}{
		{
			name: "success valid properties",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type: parser.NodeList,
						Children: []*parser.ASTNode{
							{Type: parser.NodeKeyword, Value: ":name"},
							{Type: parser.NodeString, Value: "Alice"},
							{Type: parser.NodeKeyword, Value: ":age"},
							{Type: parser.NodeNumber, Value: "30"},
							{Type: parser.NodeKeyword, Value: ":active"},
							{Type: parser.NodeBoolean, Value: "true"},
						},
					},
				},
			},
			wantAttrs: map[string]any{
				":name":   "Alice",
				":age":    30,
				":active": true,
			},
			expectError: false,
		},
		{
			name: "error empty command",
			ast: &parser.ASTNode{
				Children: nil,
			},
			expectError: true,
		},
		{
			name: "error missing props keyword",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":wrong"},
					{Type: parser.NodeList},
				},
			},
			expectError: true,
		},
		{
			name: "error expected node list",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{Type: parser.NodeString, Value: "not-a-list"},
				},
			},
			expectError: true,
		},
		{
			name: "error empty props list",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type:     parser.NodeList,
						Children: nil,
					},
				},
			},
			expectError: true,
		},
		{
			name: "error key is not a keyword",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type: parser.NodeList,
						Children: []*parser.ASTNode{
							{Type: parser.NodeString, Value: "not-a-keyword"},
							{Type: parser.NodeString, Value: "value"},
						},
					},
				},
			},
			expectError: true,
		},
		{
			name: "error missing value for key",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type: parser.NodeList,
						Children: []*parser.ASTNode{
							{Type: parser.NodeKeyword, Value: ":name"},
						},
					},
				},
			},
			expectError: true,
		},
		{
			name: "error duplicate key",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type: parser.NodeList,
						Children: []*parser.ASTNode{
							{Type: parser.NodeKeyword, Value: ":name"},
							{Type: parser.NodeString, Value: "Alice"},
							{Type: parser.NodeKeyword, Value: ":name"},
							{Type: parser.NodeString, Value: "Bob"},
						},
					},
				},
			},
			expectError: true,
		},
		{
			name: "error invalid boolean value",
			ast: &parser.ASTNode{
				Children: []*parser.ASTNode{
					{Type: parser.NodeKeyword, Value: ":props"},
					{
						Type: parser.NodeList,
						Children: []*parser.ASTNode{
							{Type: parser.NodeKeyword, Value: ":active"},
							{Type: parser.NodeBoolean, Value: "maybe"},
						},
					},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index := 0
			got, err := getProps(tt.ast, ":props", &index)

			if (err != nil) != tt.expectError {
				t.Fatalf("getProps() error = %v, expectError %v", err, tt.expectError)
			}

			if !tt.expectError {
				if !reflect.DeepEqual(got, tt.wantAttrs) {
					t.Errorf("getProps() got attrs = %v, want %v", got, tt.wantAttrs)
				}
			}
		})
	}
}
