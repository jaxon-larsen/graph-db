# CS4450 Final Project: `graphdb`

Authors: Jaxon Larsen and Joshua Slaugh

# Project Summary

This was a fun, though surprisingly difficult project. A graph database is essentially a graph data structure with persistence and an engine for manipulating and traversing the nodes and edges. As part of the project, we created a query language for this interaction. Nodes have properties (like "type"), and edges that connect nodes and also have properties (like "weight"). Before starting the project, we ensured that we had a robust idea of what we were building. We developed early versions of our database schema and query language. As we built, we updated our documentation to reflect changes we made along the way.

Our project consists of an implementation of the query language, the user interface which takes in the language, the parser, which parses the user's strings, and the database, which manipulates data based on the commands sent by the parser, and saves changes to persistent storage.

## Language

Looking at various graph database implementations, we were inspired mostly by Neo4j (the most popular graph database) when it came to the language. To create two nodes with an edge between them in Neo4j, you might use something like this:

```cypher
MATCH (a:Node {name: 'Alice'}), (b:Node {name: 'Bob'})
CREATE (a)-[r:RELATED_TO {roles: ['related']}]->(b)
```

This seemed functional, and there are a lot of interesting tricks that are possible with this format. Drawing from that inspiration, our initial prototype for the query language looked like this:

```text
(createNode :label [<label>] :props {<props>})
(createRelation :from <identifier 1> :to <identifier 2> :label [<label>] :props {<props>})
```

We were not completely satisfied with the number of different brackets that all seemed to serve the same purpose of grouping information and decided to use only parentheses. Here was our final design:

```text
(addNode :id <identifier> :props (<props>))
(addEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>))
```

This nested parenthesis style is superficially similar to s-expressions, most famously used by the Lisp family of programming languages. There several some differences, such as:
* We use named keyword arguments that can appear in any order, while s-expressions generally rely on positional arguments.
* S-expressions evaluate recursively, while our nested parentheses are simply used to group information.
The similarities that do exist influenced our decision to use Racket for the second phase of the project. 

## Command-Line Interface

Most CLI database tools use a Read-Evaluate-Print Loop (REPL). We specifically looked at the MySQL CLI when designing ours. A command is executed, the database updates, and output (either error or success, and perhaps some metadata) is returned, at which point another command can be inputted. Something else we wanted to have was multi-line queries. This is natural for SQL, which has statements execute through semicolons, and also for s-expressions. In our current code, really only query commands reach multiple lines in practice, but it is a helpful feature to have if we ever decide to expand functionality.

## Parser

The parser is split into two parts, the parser and the lexer. The lexer converts the string input to tokens. The parser converts the tokens into syntax tree nodes which match the structure of the commands. The execution engine acts as the bridge between the parser and the storage. It exposes the public user interface. The REPL is a user of the engine's interface. It takes user input, passes it to the engine, and then displays the output it gets back.

## Persistence

While running, the program stores the graph in memory. CRUD actions run immediately on this in-memory struct, and each is also applied to a write-ahead log (WAL), which acts as our persistent database storage, split into two files: an edge file and a node file. For instance, when a node is added, a line (or record) is appended to the node file. When an edge is deleted, a record is appended to the edge file. The original, obsolete addition record is retained until the database compacts upon user command. The same applies to updates. A basic heuristic for reading the files is that the most recent record is the canonical one. We also included cascading deletion of edges when their respective nodes are deleted.

We wanted these database files to be human-readable and interactable purely through text instead of requiring a specialized tool to interact with. Looking back on it, two files is a little clunky, and it probably would have been best to keep everything in one file, using the number of pipes in each line to delineate between node and edge. This would probably make things a little slower, though. We also decided on using JSON for attributes because the languages we used had built-in JSON support already.

Examples:

```text
Edge: +alice|bob|manages|{"rating":5,"since":2021}
Node: +alice|{"active":true,"level":5,"name":"Alice","role":"Lead"}
```

## Traversal & Querying

The engine provides `getNode` and `getEdge`, to obtain specific entities, as well as `matchNodes` and `matchEdges` to filter out only specific nodes and edges. We also support BFS algorithms that find the shortest path between two nodes and find all neighbors within a certain depth. The `query` command chains several commands together to, for instance, get all nodes within 5 hops that have certain properties.

# Go Experience

## Overview & Language Philosophy

Go is a fairly new language, created by Google and originally announced in 2009, that has steadily gained mainstream adoption, especially in backend development. It “focuses on simplicity, reliability, and efficiency, specifically designed to make it easy to build software at scale” ([Effective Go](https://go.dev/doc/effective_go)). Go is optimized for fast development, being fast to run, quick to compile, and easy to learn. Many cloud-native systems like Docker and Kubernetes are written in Go, as well as CLI tools like the GitHub CLI and database systems like CockroachDB and InfluxDB.

## Types

Go is statically and strongly typed. In our project, it meant that we could easily define what types are to be used for which data structure. Go was designed for large codebases, and many of the language features made it easy to avoid errors that were dangerously subtle in Racket. 

## Error Handling

Go error handling is famously verbose. Every potential error must be handled individually. This isn’t too bad in a program like a REPL where tailored error messages are important, but writing

```go
if err != nil {
	return err
}
```

over and over certainly got a little tiring. Luckily, the string formatting flexibility is good enough in both languages that it wasn’t too difficult to port error messages over.

## Syntax

Go’s focus on syntax simplicity is significant: the language only has 25 keywords. For instance, there’s no while loop, only a multifunctional for loop. This syntax simplicity doesn’t mean less functionality, only that complexity is marshalled off to other areas. For instance, instead of using public or private, Go uses lowercase or uppercase first letters of functions to indicate whether they can be shared.

The language is very opinionated about style and conventions. There are only a few idiomatic ways to write most Go problems, while Racket is incredibly flexible. It is also designed to be quick to write and optimized to be quick to compile. Some opinionated language features were a hassle. Unused variables or other things that would be considered nitpicks in other languages might cause compiler errors in Go.

# Racket Experience

## Overview & Language Philosophy

Racket is a very unique programming language. It is a primarily functional programming language with a dynamic type system. It includes tools for running tests, generating documentation, and an IDE called DrRacket. Racket is compiled to bytecode via Chez Scheme, but both the `racket` command line tool and DrRacket run interactively as a REPL. One large advantage to using Racket is the cohesion of the ecosystem and the ease of running and testing code.

Racket’s heritage comes through Lisp, which started as a mathematical notation language for lambda calculus. It includes homoiconicity: treating code and data as the same structure, which allows extreme flexibility and creating domain-specific languages. Scheme was a simplified version of Lisp, which had become convoluted over the years, and Racket a modern realization of Scheme.

## Types

One of the most noticeable differences between Racket and Go is that Racket is dynamically typed, although both are strongly typed. Dynamic type systems provide much more flexibility in exchange for a higher risk of runtime errors. What this looks like in Racket is functions with arguments and returns which can be of any type. One example of Racket making use of this is using its false value `#f` instead of a traditional none or null type. While there are definitely benefits to having a dynamic type system, such as quick iteration, for larger projects it can make the code harder to follow and lead to unintended errors.

Racket defines a hierarchy of number types so that simple numbers are subsets of complex numbers. This makes converting between, say, ints and floats is easier than in Go. And while Go has no sense of “truthy” or “falsy” values, Racket treats every value as true when evaluated as a boolean except for `#f`.

## Error Handling

Racket handles errors using exceptions. In contrast to the error return types in Go the exceptions in Racket massively simplified the error handling logic. Exceptions allow you to decide what parts of your program need to handle errors, and how they should respond to them. Exceptions do not show where and what errors will occur as clearly as error types, but can be just as versatile in well thought out programs.

## Pattern Matching

Pattern matching is a traditionally functional feature that is not present in Go. Pattern matching is a very useful tool which our Racket implementation makes extensive use of to simplify code in ways that Go is unable to match. The power of pattern matching in Racket becomes especially clear when processing commands, and we suspect that with more experience the code could have been simplified even more.

## Syntax

The syntax of Racket is made up of s-expressions. The syntax is incredibly dense and has many levels of nesting which can make it hard to understand, but you can say a lot with very little code. Our Racket implementation didn’t have nearly as many lines of code as the Go implementation, but the readability definitely takes a hit. Racket also does not include any type information in the syntax which can make it much less obvious what a piece of code is doing. Overall Racket has a much more concise syntax, but it can lack important information for someone who did not write the code.

# Limitations, Next Steps, & Conclusion

The intention of our project was not to replace any production graph databases, but to learn about how they worked and flex our programming language muscles along the way. We ironed out all bugs we found during development, but the coverage on our test cases is spotty, and for a truly robust program, we would write more and better tests. The database is not suitable for large amounts of data because the program loads everything into RAM at once. Additionally, no indexing is present, so large queries could become slow even if we did load data partially. And it would be difficult to build a large database because the language only allows the creation of one node or edge per line of commands.

While we had many ideas that did not make it into the final project, we are both happy with where it’s at right now. For a couple of examples, we could add converting to another graph format, concurrency and asynchronous features, indexing, comments in our query language, or many other things.

Overall, this was an interesting project. We were able to build something very similar to what we envisioned and learn a lot along the way.