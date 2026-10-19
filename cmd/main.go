package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Node struct {
	ID    string
	Attrs map[string]any
}

type Edge struct {
	Source string
	Target string
	Rel    string
	Attrs  map[string]any
}

type GraphDB struct {
	Path     string
	Nodes    map[string]*Node
	OutEdges map[string][]*Edge
	InEdges  map[string][]*Edge
}

type Session struct { // Used to switch which DB is active in the CLI
	DB *GraphDB
}

func (db *GraphDB) addNode(id string, attrs map[string]any) error {
	return nil
}

func (db *GraphDB) addEdge(source, target, rel string, attrs map[string]any) error {
	return nil
}

func (db *GraphDB) updateNode(id string, props map[string]any, remKeys []string) error {
	return nil
}

func (db *GraphDB) updateEdge(source, target, rel string, props map[string]any, remKeys []string) error {
	return nil
}

func (db *GraphDB) deleteNode(id string) error {
	return nil
}

func (db *GraphDB) deleteEdge(source, target, rel string) error {
	return nil
}

func newGraph(path string) *GraphDB {
	return &GraphDB{
		Path:     path,
		Nodes:    make(map[string]*Node),
		OutEdges: make(map[string][]*Edge),
		InEdges:  make(map[string][]*Edge),
	}
}

func (s *Session) processCommand(cmd string) error {
	if !strings.HasPrefix(cmd, "(") || !strings.HasSuffix(cmd, ")") {
		return fmt.Errorf("command must be enclosed in parentheses")
	}

	if cmd == "(help)" {
		fmt.Println("Available commands: ...")
		return nil
	}

	if s.DB == nil && !strings.HasPrefix(cmd, "(use") {
		return fmt.Errorf("no database selected; run (use :path <dir>) first")
	}
	return nil
}

func isBalanced(s string) bool {
	count := 0
	quotes := false
	for _, ch := range s {
		switch ch {
		case '"':
			quotes = !quotes
		case '(':
			if !quotes {
				count++
			}
		case ')':
			if !quotes {
				count--
			}
		}
	}
	return count <= 0 && strings.HasPrefix(strings.TrimSpace(s), "(")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var buffer strings.Builder
	session := &Session{}

	fmt.Println("Welcome to the Graph DB CLI! Get started with (help).")

	for {
		if buffer.Len() == 0 {
			fmt.Print("graph> ")
		} else {
			fmt.Print("    -> ")
		}

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		} else if buffer.Len() == 0 && !strings.HasPrefix(line, "(") {
			if err := session.processCommand(line); err != nil {
				fmt.Println("Error:", err)
			}
			continue
		}

		buffer.WriteString(line)
		buffer.WriteByte(' ') // adds a space so that lines are separated

		cmd := strings.TrimSpace(buffer.String())
		if isBalanced(cmd) {
			if cmd == "(exit)" {
				break
			}
			if err := session.processCommand(cmd); err != nil {
				fmt.Println("Error:", err)
			}
			buffer.Reset()
		}
	}
}
