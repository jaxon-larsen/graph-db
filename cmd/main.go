package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jaxon-larsen/graph_db/internal/graph"
)

type Session struct { // Used to switch which DB is active in the CLI
	DB *graph.GraphDB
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

	if strings.HasPrefix(cmd, "(use :path ") {
		path := cmd[:11]
		db, err := graph.Open(path)
		if err != nil {
			return err
		}
		s.DB = db
	}

	if cmd == "(compact)" {
		s.DB.Compact()
	}
	return nil
}

func isBalanced(s string) bool {
	trimmed := strings.TrimSpace(s)
	if !strings.HasPrefix(trimmed, "(") {
		return false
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
					return false
				}
			}
		}
	}

	return count == 0 && !quotes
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

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
