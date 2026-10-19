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
  - Node: `+Bob|{"hair":"brown","eyes":"green"}`
  - Edge: `+Bob|Alice|Hatred|{"weight":999}`

### Validation & Error Handling
- **`addNode`**: Returns an error if the node ID already exists.
- **`updNode`**: Returns an error if the node ID is not found. Applies property updates and removals in memory, then appends the full merged JSON to `nodes.txt`.
- **`addEdge`**: 
  - Validates that both source and target nodes exist in `Nodes` (returns error if either is missing).
  - Enforces edge uniqueness on `(Source, Target, Rel)` by checking `OutEdges[source]` for an existing edge with the same target and relation. Returns an error if the edge already exists.
- **`updEdge`**: Returns an error if the edge does not exist. Applies property updates and removals in memory, then appends the full merged JSON to `edges.txt`.
- **`delEdge`**: Returns an error if the edge does not exist. Removes the edge from in-memory `OutEdges[source]` and `InEdges[target]`, then appends `-<Source>|<Target>|<Rel>` tombstone to `edges.txt`.

### Deletions & Tombstones
- Deleting an entity appends a tombstone to the file:
  - Node tombstone: `-Bob` (in `nodes.txt`)
  - Edge tombstone: `-Bob|Alice|Hatred` (in `edges.txt`)

### Cascade Deletion
- When a node is deleted (`delNode :id <ID>`):
  - In-memory: The node and all edges (in `OutEdges` and `InEdges`) are immediately deleted.
  - Disk: Only `-<ID>` is appended to `nodes.txt`. Edge tombstones are not written to `edges.txt`.
  - On startup: `nodes.txt` is loaded before `edges.txt`. Any edge whose source or target node is not present in memory is discarded.
  - The `compact` command does a similar thing, removing all tombstones, obsolete updates, and dangling edges.