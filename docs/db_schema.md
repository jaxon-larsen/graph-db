# Database Schema

## Nodes
- Stored in `nodes.txt`
- Format: `+<ID>|<Attributes JSON>`
- Example: `+Bob|{"hair":"brown","eyes":"green"}`

## Edges
- Stored in `edges.txt`
- Format: `+<Source ID>|<Target ID>|<Relationship>|<Attributes JSON>`
- Example: `+Bob|Alice|Hatred|{"weight":999}`

## CRUD and Persistence

### Appends & Updates
- Adding or updating appends a line to the end of the file:
  - Node update: `+Bob|{"hair":"brown","eyes":"green"}`
  - Edge update: `+Bob|Alice|Hatred|{"weight":999}`
- The latest record is the one that's applied.

### Deletions & Tombstones
- Deleting an entity appends a tombstone to the file:
  - Node tombstone: `-Bob` (in `nodes.txt`)
  - Edge tombstone: `-Bob|Alice|Hatred` (in `edges.txt`)

### Cascade Deletion
- When a node is deleted (`deleteNode :id <ID>`):
  - In-memory: The node and all edges (in `OutEdges` and `InEdges`) are immediately deleted.
  - Disk: Only `-<ID>` is appended to `nodes.txt`. Edge tombstones are not written to `edges.txt`.
  - On startup: `nodes.txt` is loaded before `edges.txt`. Any edge whose source or target node is not present in memory is discarded.
  - The `compact` command does a similar thing, removing all tombstones, obsolete updates, and dangling edges.

## In-Memory Structures

```go
type Node struct {
    ID    string
    Attrs map[string]any
}

type Edge struct {
    Source string
    Target string
    Rel    string
    Attrs  map[string]any
}

type GraphDB struct {
    Nodes    map[string]*Node
    OutEdges map[string]map[string]map[string]*Edge // [source][rel][target]
    InEdges  map[string]map[string]map[string]*Edge // [target][rel][source]
}
```