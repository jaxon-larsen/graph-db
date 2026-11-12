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
	engine, err := engine.NewEngine("db")
	if err != nil {
		println(err.Error())
		return
	}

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
REPL:
	(help)					Output commands
	(exit)					Exit the CLI
Database:
	(use :path <dir>)		Open or create a database
	(execute :path <file)	Run the file
	(compact)				Clean up dead nodes and edges
	(dump)					Print all nodes and edges
Mutations:
	(addNode :id <identifier> :props (<props>))
	(addEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>))
	(updNode :id <identifier> :props (<props>) :del (<keys>))
	(updEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>) :del (<keys>))
	(delNode :id <identifier>)
	(delEdge :from <identifier 1> :to <identifier 2> :rel <relation>)
Queries:
	(matchNodes :where (<props>))
	(getNode :id <identifier>)
	(matchEdges :from <identifier 1> :to <identifier 2> :rel <relation> :where (<props>))
	(getEdge :from <identifier 1> :to <identifier 2> :rel <relation>)
	(path :from <identifier 1> :to <identifier 2>)
	(neighbors :id <identifier> :depth <depth> :direction <"in"|"out"|"both"> :rel <relation>)
	(query <match command> [<modifier>...])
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
				println(graph.FormatNodeList(nodes))
			}

			if edges != nil {
				println(graph.FormatEdgeList(edges))
			}
		}
		buffer.Reset()
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
