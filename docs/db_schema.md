# Database Schema

## Nodes
- Stored in `nodes.txt`
- `Name/ID (string)|Label (string)|Attributes (list of maps, comma-separated)`
- 

## Edges
- Stored in `edges.txt`
- `Start Name/ID (string)|End Name/ID (string)|Relationship (string)|Attributes (list of maps, comma-separated)`

## CRUD
Adding or updating adds a line to the end of the file:
`+Bob|Person|hair=brown,eyes=green`
`+Bob|Alice|Hatred|weight=999`
Whatever option is at the bottom is the updated version.
Maybe these are stored in-memory as a map?

Removing something will append a "tombstone" to the end of the file:
`-Bob`
`-Alice|Bob`

On exit or the running of the vacuum command, those tombstones and updated records will be reconciled, that only the most recent version persists.

## In-Memory
```go
type Node struct {
    Name  string
    Label string
    Attrs map[string]string
}

type Edge struct {
    Source string
    Target string
    Rel    string
    Attrs  map[string]string
}

type GraphDB struct {
    Nodes map[string]*Node
    LabelIndex map[string]map[string]struct{}
    OutEdges map[string]map[string]map[string]Edge
    InEdges map[string]map[string]map[string]Edge
}
```