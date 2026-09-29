# Commands

## Data Manipulation

### Syntax for creating a new node
    (createNode :label [<label>] :props {<props>})

### Syntax for creating a new relationship between nodes
    (createRelation :from <identifier 1> :to <identifier 2> :label [<label>] :props {<props>})

### Update properties
    (updateNode :id <identifier> :props {<props>})

    (updateRelation :id <identifier> :props {<props>})

### Delete node 
Node deletion cascades, and deletes all invalid relations

    (deleteNode :id <identifier>) 

### Delete relation
    (deleteRelation :id <identifier>)

## Data Querying
### Query commmand
the Query command takes as a first argument a command that returns 1 or more nodes, then any number of modifiers that take 1 or more nodes and return 1 or more nodes.

    (query <match command> [<modifier>])

Usage:

    (query
        (matchNodes :label <label> :where {<props>})
        (relatives :from <label> :direction <in|out> :label <label>)
        (filter :props {<props>})
        (return :propNames [<propName>])
    )

### Match nodes 
Gets all nodes that match label and props

    (matchNodes :label <label> :where {<props>})

Gets one node

    (getNode :id <identifier>)

### Get related nodes
Gets all nodes that have relationship of label

    (relatives :from <identifier> :direction <in|out> :label <label> :depth <depth=1>)

### Filter 

    (filter :props {<props>})

### Query output
return the selected props for all nodes

    (return :propNames [<propName>])

### Find shortest path
Gets all nodes in the path between from and to

    (path :from <identifier 1> :to <identifier 2>)


View node and all connections wihtin X hops
Find the shortest path from one node to another

## Other
Clean up dead records (VACCUM/COMPACT)
USE <database> (two files contained within a folder?)
EXECUTE <file>