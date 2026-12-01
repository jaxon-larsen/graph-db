# CS 4450 Graph Database Project

Authors: Joshua Slaugh and Jaxon Larsen

## Background

Welcome to our graph database project!

A graph database is just a fancier version of a graph data structure with persistence. We've also created a query language to interact with the database. There are nodes, which have properties (like "type"), and edges that connect nodes and also have properites (like "weight"). The database engine manipulates and traverses these nodes and edges. View our model in code [here](go/internal/graph/model.go).

## Getting Started

### Prerequisites
* Go 1.25+
* Racket 8.0+

### Running the Go Implementation
```bash
cd go
go run ./cmd
```
By default, the REPL opens or creates a database (two .wal files) in `go/db/`. You can switch to a new database using `(use :path <dir>)`.

To run Go tests:
```bash
cd go
go test ./...
```

### Running the Racket Implementation
```bash
cd racket
racket main.rkt
```

To run Racket tests:
```bash
cd racket
raco test tests
```

### Generating Documentation

For Go:
```bash
cd go
go doc -all ./internal/graph
go doc -all ./internal/engine
go doc -all ./internal/parser
```

For Racket:
```bash
cd racket
raco scribble --htmls --dest doc scribblings/graph_db_racket.scrbl
```

### Example Queries
```
graph> (addNode :id "alice" :props (:role "admin" :age 30))
graph> (addNode :id "bob" :props (:role "user"))
graph> (addEdge :from "alice" :to "bob" :rel "manages")
graph> (matchNodes :where (:role "admin"))
graph> (path :from "alice" :to "bob")
```

Or, try running `(execute :path "scripts/test_graph")` to read in commands from a file. View the full language specification [here](docs/query_lang.md).

## Design

Our project consists of an implementation of the query language, the user interface (Go code [here](go/cmd/main.go)) which takes in the language, the [parser](go/internal/parser/parser.go), which parses the user's strings, and the database [engine](go/internal/engine/engine.go), which manipulates data based on the commands sent by the parser, and saves changes to persistent storage.

The parser is split into two parts, the parser and the [lexer](go/internal/parser/lexer.go). The lexer converts the string input to tokens. The parser converts the tokens into syntax tree nodes which match the structure of the commands. The execution engine acts as the bridge between the parser and the [storage](go/internal/graph/storage.go). It exposes the public user interface. The REPL is a user of the engine's interface. It takes user input, passes it to the engine, and then displays the output it gets back.

While running, the program stores the graph in memory. [CRUD](go/internal/graph/crud.go) actions run immediately on this in-memory struct, and each is also applied to a write-ahead log (WAL), which acts as our persistent database storage, split into two files: an edge file and a node file. For instance, when a node is added, a line (or record) is appended to the node file. When an edge is deleted, a record is appended to the edge file. The original, obsolete addition record is retained until the database compacts upon user command. The same applies to updates. The most recent record is the canonical one.

### Project Structure

```
├── 📁docs - Shared database and language specifications
│   ├── db_schema.md - How data is persisted.
│   ├── format.md - Output of commands.
│   └── query_lang.md - Syntax and functionality of commands.
├── 📁scripts - Shared test scripts and sample queries
│   └── test_graph
├── 📁go - Imperative implementation
│   ├── 📁cmd
│   │   └── main.go - Entrypoint. Runs the REPL.
│   ├── 📁db - Default Go WAL database files
│   ├── 📁internal
│   │   ├── 📁engine
│   │   │   ├── engine_test.go
│   │   │   └── engine.go
│   │   ├── 📁graph
│   │   │   ├── crud.go
│   │   │   ├── format.go
│   │   │   ├── model.go
│   │   │   ├── storage.go
│   │   │   └── traversal.go
│   │   └── 📁parser
│   │       ├── ast.go
│   │       ├── lexer_test.go
│   │       ├── lexer.go
│   │       ├── parser_test.go
│   │       ├── parser.go
│   │       └── token.go
│   └── go.mod
├── 📁racket - Functional implementation
│   ├── 📁scribblings
│   │   └── graph_db_racket.scrbl
│   ├── 📁src
│   │   ├── 📁engine
│   │   │   └── engine.rkt
│   │   ├── 📁graph
│   │   │   ├── crud.rkt
│   │   │   ├── format.rkt
│   │   │   ├── model.rkt
│   │   │   ├── storage.rkt
│   │   │   └── traversal.rkt
│   │   └── 📁parser
│   │       ├── ast.rkt
│   │       ├── lexer.rkt
│   │       ├── parser.rkt
│   │       └── token.rkt
│   ├── 📁tests
│   │   ├── 📁engine
│   │   │   └── engine_test.rkt
│   │   └── 📁parser
│   │       ├── lexer_test.rkt
│   │       └── parser_test.rkt
│   ├── info.rkt
│   └── main.rkt
├── .gitignore
└── README.md
``` 

### Language and Database Specification

Before starting the project, we ensured that we had a robust idea of what we were building. We developed early versions of our [database schema](docs/db_schema.md) (mostly Jaxon's work) and [query language](docs/query_lang.md) (mostly Joshua's work). As we built, we updated the documentation to keep it current.

## Challenges

* Staying organized as a team.
* Determining exactly how to format the language and storage.
* Chaining commands together with `query` and allowing for keywords in any order led to many function rewrites.
* Staying in scope and not adding a bunch of new things.

## Limitations

* Although we have a few good tests, overall coverage is spotty. 
* We have many ideas and not enough time to implement them (converting to another graph format, concurrency and asynchronous features, etc.).
* The entire graph is always loaded into RAM.
* No indexing is present.
* No comments are possible.

## Next Steps

* Giving the query language and engine cool names.