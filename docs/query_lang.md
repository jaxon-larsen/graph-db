# Commands

Data in quotes are strings, otherwise it's evaluated as a float/int. We can also support true/false.
Format for <props>: :<key1> <val1> :<key2> <val2>...
Format for <keys>: :<key1> :<key2>...

## Data Manipulation

### Syntax for creating a new node
:props is optional

    (createNode :id <identifier> :props (<props>))

### Syntax for creating a new relationship between nodes
:props is optional

    (createRelation :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>))

### Update properties
Each update must use at least one of :props or :rem

    (updateNode :id <identifier> :props (<props>) :rem (<keys>))

    (updateRelation :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>) :rem (<keys>))

### Delete node 
Node deletion cascades, and deletes all invalid relations

    (deleteNode :id <identifier>) 

### Delete relation
    (deleteRelation :from <identifier 1> :to <identifier 2> :rel <relation>)

## Data Querying

### Standalone Queries
These commands can execute directly at the top level, and can also be used as the initial match command in a pipeline.

#### Match nodes 
Gets all nodes that match specified properties. :where finds exact key-value pairs. No arguments (matchNodes) results in returning every node.

    (matchNodes :where (<props>))

Gets one node

    (getNode :id <identifier>)

#### Find shortest path
Gets all nodes in the path between from and to

    (path :from <identifier 1> :to <identifier 2>)

#### Neighbors
View node and all connections within X hops. :depth defaults to 1.

    (neighbors :id <identifier> :depth <depth>)

### Combinable Queries

#### Query command
The `query` command takes as a first argument a command that returns 1 or more nodes, then any number of modifiers that take 1 or more nodes and return 1 or more nodes.

    (query <match command> [<modifier>])

Usage:

    (query
        (matchNodes :where (<props>))
        (relatives :direction <in|out> :rel <relation> :where (<edge-props>))
        (filter :where (<props>))
        (return :props (<keys>))
    )

#### Pipeline Modifiers

##### Get related nodes
Gets all nodes that have relationships matching `:rel` and optional edge property filters `:where`. `:depth` defaults to 1.

    (relatives :direction <in|out> :rel <relation> :where (<props>) :depth <depth>)

##### Filter

    (filter :where (<props>))

##### Query output
Return the selected props for all matched nodes. If omitted at the end of a (query), the full object is returned.

    (return :props (<keys>))

## Other
(compact): cleans up tombstones
(use :path <database path>): switch target database
(execute :path <query file path>): executes script
(dump): prints the entire graph
(help): displays list of commands