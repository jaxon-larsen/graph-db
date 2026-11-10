# Commands

Data in quotes are strings, otherwise it's evaluated as a float/int. We can also support true/false.
Keywords start with a colon (e.g. `:id`, `:props`, `:del`). Parameters can appear in any order.
Format for <props>: :<key1> <val1> :<key2> <val2>...
Format for <keys>: :<key1> :<key2>...

## Data Manipulation

### Syntax for creating a new node
:props is optional

    (addNode :id <identifier> :props (<props>))

### Syntax for creating a new relationship between nodes
:props is optional

    (addEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>))

### Update properties
Each update must use at least one of :props or :del.

    (updNode :id <identifier> :props (<props>) :del (<keys>))

    (updEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>) :del (<keys>))

### Delete node 
Node deletion cascades, and deletes all invalid relations

    (delNode :id <identifier>) 

### Delete relation
    (delEdge :from <identifier 1> :to <identifier 2> :rel <relation>)

## Data Querying

### Standalone Queries
These commands execute directly at the top level. Node queries can also be used as the initial match command in a pipeline.

#### Match nodes 
Gets all nodes that match specified properties. :where finds exact key-value pairs. No arguments (matchNodes) results in returning every node.

    (matchNodes :where (<props>))

Gets one node. Returns `nil` if the node does not exist.

    (getNode :id <identifier>)

#### Match edges
Gets all edges matching relationship name and/or properties. All parameters are optional. No arguments (matchEdges) returns every edge.

    (matchEdges :from <identifier 1> :to <identifier 2> :rel <relation> :where (<props>))

Gets one edge. Returns `nil` if the edge does not exist.

    (getEdge :from <identifier 1> :to <identifier 2> :rel <relation>)

#### Find shortest path
Gets all nodes in the path between from and to. Returns an empty list if no path exists.

    (path :from <identifier 1> :to <identifier 2>)

#### Neighbors
View all connections for a node within X hops. :depth defaults to 1. :direction can be in, out, or both (defaults to both). :rel is an optional filter.

    (neighbors :id <identifier> :depth <depth> :direction <in|out|both> :rel <relation>)

### Combinable Queries

#### Query command
The `query` command takes as a first argument a command that returns nodes (`matchNodes`, `getNode`, `path`, or `neighbors`), then any number of modifiers that take nodes and return nodes. If the initial command or any modifier produces zero matching nodes, the pipeline returns an empty list. Results are deduplicated by node ID between steps.

    (query <match command> [<modifier>...])

Usage:

    (query
        (matchNodes :where (<props>))
        (neighbors :direction <in|out|both> :rel <relation> :depth <depth>)
        (matchNodes :where (<props>))
    )

#### Pipeline Modifiers

##### Get neighboring nodes
Gets all nodes connected to the in-flight nodes within X hops. :depth defaults to 1. :direction can be in, out, or both (defaults to both). :rel is an optional filter.

    (neighbors :direction <in|out|both> :rel <relation> :depth <depth>)

##### Filter nodes
Narrows the nodes to those matching specified properties. If :where is omitted, all nodes pass through.

    (matchNodes :where (<props>))

## Other
`(compact)`: cleans up tombstones
`(use :path <database path>)`: switch target database
`(execute :path <query file path>)`: executes script
`(dump)`: prints the entire graph
`(help)`: displays list of commands
`(exit)`: exits the REPL
