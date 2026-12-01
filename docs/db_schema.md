# Database Schema

## Nodes
- Stored in `nodes.wal`
- Format: `+<ID>|<Properties JSON>`
- Tombstone: `-<ID>`
- Example: `+Bob|{"hair":"brown","eyes":"green"}`

## Edges
- Stored in `edges.wal`
- Format: `+<Source ID>|<Target ID>|<Relationship>|<Properties JSON>`
- Tombstone: `-<Source ID>|<Target ID>|<Relationship>`
- Example: `+Bob|Alice|Hatred|{"weight":999}`

## CRUD and Persistence

### Appends & Updates
- Adding or updating appends a line to the end of the file:
  - Node: `+Bob|{"hair":"brown","eyes":"green"}`
  - Edge: `+Bob|Alice|Hatred|{"weight":999}`

### Validation & Error Handling
- **Identifier Validation**: Returns an error if any node ID, target ID, or relationship contains `|`, `\r`, or `\n`, or is empty/whitespace.
- **`getNode`**: Returns `nil` if the node ID is not found.
- **`getEdge`**: Returns `nil` if the edge does not exist.
- **`addNode`**: Returns an error if the node ID already exists.
- **`updNode`**: Returns an error if the node ID is not found. Applies property deletions (:del) first, then property updates (:props) in memory, and appends the full merged JSON to `nodes.wal`.
- **`addEdge`**: 
  - Validates that both source and target nodes exist in `Nodes` (returns error if either is missing).
  - Enforces edge uniqueness on `(Source, Target, Rel)` by checking `OutEdges[source]` for an existing edge with the same target and relation. Returns an error if the edge already exists.
- **`updEdge`**: Returns an error if the edge does not exist. Applies property deletions (:del) first, then property updates (:props) in memory, and appends the full merged JSON to `edges.wal`.
- **`delEdge`**: Returns an error if the edge does not exist. Removes the edge from in-memory `OutEdges[source]` and `InEdges[target]`, then appends `-<Source>|<Target>|<Rel>` tombstone to `edges.wal`.

### Deletions & Tombstones
- Deleting an entity appends a tombstone to the file:
  - Node tombstone: `-Bob` (in `nodes.wal`)
  - Edge tombstone: `-Bob|Alice|Hatred` (in `edges.wal`)

### Cascade Deletion
- When a node is deleted (`delNode :id <ID>`):
  - In-memory: The node and all edges (in `OutEdges` and `InEdges`) are immediately deleted.
  - Disk: `-<ID>` is appended to `nodes.wal`, and corresponding tombstones to `edges.wal`.
  - On startup: `nodes.wal` is loaded before `edges.wal`. Any edge whose source or target node is not present in memory is discarded.
  - The `compact` command does a similar thing, removing all tombstones, obsolete updates, and dangling edges.