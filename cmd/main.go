package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jaxon-larsen/graph_db/internal/engine"
	"github.com/jaxon-larsen/graph_db/internal/graph"
)

// Intro and REPL
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var buffer strings.Builder
	// session := &Session{}
	engine := engine.NewEngine("test")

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
			_, _, _, err := engine.ProcessCommand(line)
			if err != nil {
				fmt.Println(err.Error())
			}
			continue
		}

		buffer.WriteString(line)
		buffer.WriteByte(' ') // adds a space so that lines are separated

		cmd := strings.TrimSpace(buffer.String())

		// Built in repl commands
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
			buffer.Reset()
			continue
		}

		if cmd == "(exit)" {
			return
		}

		nodes, edges, status, err := engine.ProcessCommand(cmd)
		if err != nil && err.Error() == "Error unexpected EOF" {
			continue
		}

		if err != nil {
			println(err.Error())
		} else {
			if status != "" {
				println(status)
			}

			if nodes != nil {
				if len(nodes) == 1 {
					println(graph.FormatNode(nodes[0]))
				} else if len(nodes) > 1 {
					println(graph.FormatNodeList(nodes))
				} else {
					println("No nodes to print")
				}
			}

			if edges != nil {
				if len(edges) == 1 {
					println(graph.FormatEdge(edges[0]))
				} else if len(nodes) > 1 {
					println(graph.FormatEdgeList(edges))
				} else {
					println("No edges to print")
				}
			}
		}
		buffer.Reset()
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
