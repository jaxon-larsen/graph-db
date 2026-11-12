package engine

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/jaxon-larsen/graph_db/internal/parser"
)

func TestRunCommands(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		expected error
	}{
		// addNode tests
		{
			name:     "addNode",
			command:  `(addNode :id "a" :props (:test 4 :testing "car"))`,
			expected: nil,
		},
		{
			name:     "addNode no props",
			command:  `(addNode :id "b")`,
			expected: nil,
		},
		// addEdge tests
		{
			name:     "addEdge",
			command:  `(addEdge :from "1" :to "2" :rel "friend" :props (:test 4 :testing false))`,
			expected: nil,
		},
		{
			name:     "addEdge no props",
			command:  `(addEdge :from "1" :to "2" :rel "friendly")`,
			expected: nil,
		},
		// updNode tests
		{
			name:     "updNode",
			command:  `(updNode :id "1" :props (:test 5 ) :del (:testing))`,
			expected: nil,
		},
		{
			name:     "updNode no props",
			command:  `(updNode :id "2" :del (:testing))`,
			expected: nil,
		},
		{
			name:     "updNode no del",
			command:  `(updNode :id "1" :props (:test 5))`,
			expected: nil,
		},
		// updEdge tests
		{
			name:     "updEdge",
			command:  `(updEdge :from "1" :to "2" :rel "aquaintance" :props (:test 5) :del (:testing))`,
			expected: nil,
		},
		{
			name:     "updEdge no del",
			command:  `(updEdge :from "1" :to "2" :rel "aquaintance" :props (:toast 6))`,
			expected: nil,
		},
		{
			name:     "updEdge no props",
			command:  `(updEdge :from "1" :to "2" :rel "aquaintance" :del (:tested))`,
			expected: nil,
		},
		// Delete node test
		{
			name:     "delNode",
			command:  `(delNode :id "deleteMe")`,
			expected: nil,
		},
		// Delete edge test
		{
			name:     "delEdge",
			command:  `(delEdge :from "1" :to "3" :rel "deleteMeToo")`,
			expected: nil,
		},
		// Match nodes
		{
			name:     "matchNodes",
			command:  `(matchNodes :where (:testing true))`,
			expected: nil,
		},
		// Match all nodes
		{
			name:     "matchNodes",
			command:  `(matchNodes)`,
			expected: nil,
		},
		// Get node
		{
			name:     "getNode",
			command:  `(getNode :id "3")`,
			expected: nil,
		},
		// Path test
		{
			name:     "path",
			command:  `(path :from "1" :to "2")`,
			expected: nil,
		},
		// Neighbors test
		{
			name:     "neighbors",
			command:  `(neighbors :id "1" :depth 2)`,
			expected: nil,
		},
		// Compact test
		{
			name:     "compact",
			command:  `(compact)`,
			expected: nil,
		},
		// Dump test
		{
			name:     "dump",
			command:  `(dump)`,
			expected: nil,
		},
		// Error tests
		{
			name:     "no parens",
			command:  `addNode :id "5"`,
			expected: fmt.Errorf("Error unenclosed token"),
		},
		{
			name:     "invalid command",
			command:  `(adNode :id "5")`,
			expected: fmt.Errorf("Error invalid <command> name adNode"),
		},
		{
			name:     "unexpected eol",
			command:  `(addNode :id "5"`,
			expected: fmt.Errorf("Error unexpected EOF"),
		},
		{
			name:     "not enough args",
			command:  `(addNode :id)`,
			expected: fmt.Errorf("Error expected :id <string>"),
		},
		{
			name:     "incorrect arg",
			command:  `(addNode :id "5" :from "6")`,
			expected: fmt.Errorf("Error expected (<props>)"),
		},
		{
			name:     "empty props",
			command:  `(addNode :id "5" :props ())`,
			expected: fmt.Errorf("Error empty (<props>)"),
		},
		{
			name:     "missing props value",
			command:  `(addNode :id "5" :props (:test))`,
			expected: fmt.Errorf("Error expected <key> <value>"),
		},
		{
			name:     "empty command",
			command:  `()`,
			expected: fmt.Errorf("Error empty <command>"),
		},
		{
			name:     "no command name",
			command:  `(:id "5")`,
			expected: fmt.Errorf("Error expected <command>"),
		},
		{
			name:     "too many args",
			command:  `(addNode :id "5" :props (:test "six") :from "1")`,
			expected: fmt.Errorf("Error too many arguments"),
		},
		{
			name:     "No del or props",
			command:  `(updNode :id "1")`,
			expected: fmt.Errorf("Error :props or :del is required"),
		},
		{
			name:     "No input",
			command:  "",
			expected: fmt.Errorf("Expected [<command>...]"),
		},
		{
			name:     "Duplicate keys",
			command:  `(addNode :id "5" :props (:test true :test false))`,
			expected: fmt.Errorf("Error duplicate <key> :test"),
		},
	}

	// setup
	e, _ := NewEngine("test")
	e.RunCommands(`(addNode :id "1" :props (:test "cat" :tested 14.3 :testing false))`)
	e.RunCommands(`(addNode :id "2" :props (:test "car" :tested 13 :testing true))`)
	e.RunCommands(`(addNode :id "3" :props (:test "cat" :tested 14.3 :testing false))`)
	e.RunCommands(`(addEdge :from "1" :to "2" :rel "aquaintance" :props (:test "car" :tested 20 :testing true))`)
	e.RunCommands(`(addEdge :from "1" :to "3" :rel "deleteMeToo" :props (:test "car" :tested -17.3 :testing true))`)
	e.RunCommands(`(addNode :id "deleteMe")`)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := e.RunCommands(tt.command)

			if tt.expected == nil && err != nil {
				t.Fatalf("RunCommands(%s) error = %v", tt.command, err)
			}
			if tt.expected != nil && tt.expected.Error() != err.Error() {
				t.Fatalf("RunCommands(%s) error = %v expected error = %v", tt.command, err, tt.expected)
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
