package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/jaxon-larsen/graph_db/internal/graph"
)

// Used to switch which DB is active in the CLI
type Session struct {
	DB *graph.GraphDB
}

func (s *Session) processCommand(cmd string) error {
	if !strings.HasPrefix(cmd, "(") || !strings.HasSuffix(cmd, ")") {
		return fmt.Errorf("command must be enclosed in parentheses")
	}

	if cmd == "(help)" {
		fmt.Println(
			`Available commands:
	Database:
		(use :path <dir>)	Open or create a database
		(compact)			Clean up dead nodes and edges
		(dump)				Print all nodes and edges
		(exit)				Exit the CLI	

	Mutations:
		...

	Queries:
		...
				`)
		return nil
	}

	if s.DB == nil && !strings.HasPrefix(cmd, "(use") {
		return fmt.Errorf("no database selected; run (use :path <dir>) first")
	}

	if strings.HasPrefix(cmd, "(use :path ") {
		path := strings.TrimSpace(cmd[11 : len(cmd)-1])
		path = strings.Trim(path, "\"'")
		db, err := graph.Open(path)
		if err != nil {
			return err
		}
		s.DB = db
		fmt.Printf("Using database at: %s\n", path)
		return nil
	}

	if cmd == "(compact)" {
		if err := s.DB.Compact(); err != nil {
			return err
		}
		fmt.Println("Database compacted successfully.")
		return nil
	}

	if cmd == "(dump)" {
		nodes, edges := s.DB.Dump()
		fmt.Printf("Nodes (%d):\n", len(nodes))
		for _, n := range nodes {
			bytes, _ := json.Marshal(n.Attrs)
			fmt.Printf("  [%s] %s\n", n.ID, string(bytes))
		}
		fmt.Printf("Edges (%d):\n", len(edges))
		for _, e := range edges {
			bytes, _ := json.Marshal(e.Attrs)
			fmt.Printf("  %s -[%s]-> %s %s\n", e.Source, e.Rel, e.Target, string(bytes))
		}
		return nil
	}

	if cmd == "(exit)" {
		return nil
	}

	return fmt.Errorf("unknown command: %s", cmd)
}

type Status int

const (
	StatusInvalid = iota
	StatusIncomplete
	StatusBalanced
)

// Ensures parentheses are balanced
func checkParens(s string) Status {
	trimmed := strings.TrimSpace(s)
	if !strings.HasPrefix(trimmed, "(") {
		return StatusInvalid
	}

	count := 0
	quotes := false
	escaped := false

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '"' {
			quotes = !quotes
			continue
		}
		if !quotes {
			switch ch {
			case '(':
				count++
			case ')':
				count--
				if count < 0 {
					return StatusInvalid
				}
			}
		}
	}
	if quotes || count > 0 {
		return StatusIncomplete
	}
	return StatusBalanced
}

// Intro and REPL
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
		switch checkParens(cmd) {
		case StatusBalanced:
			if cmd == "(exit)" {
				return
			}
			if err := session.processCommand(cmd); err != nil {
				fmt.Println("Error:", err)
			}
			buffer.Reset()
		case StatusIncomplete:
			// Multi-line command; nothing to do
		case StatusInvalid:
			fmt.Println("Syntax error. Parentheses are invalid.")
			buffer.Reset()
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
