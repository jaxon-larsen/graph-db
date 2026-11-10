> Note: Used AI to help generate this

### 1. Data Mutations

#### `(addNode :id "Bob" :props (...))`
- **Success**: `Added node [Bob]`
- **Error**: `Error: node Bob already exists`

#### `(addEdge :from "Alice" :to "Bob" :rel "knows" :props (...))`
- **Success**: `Added edge Alice -[knows]-> Bob`
- **Error**: `Error: target node Bob not found`, `Error: edge Alice -> Bob (knows) already exists`

#### `(updNode :id "Bob" :props (...))`
- **Success**: `Updated node [Bob] {"eyes":"green","hair":"brown"}`
- **Error**: `Error: node Bob not found`

#### `(updEdge :from "Alice" :to "Bob" :rel "knows" :props (...))`
- **Success**: `Updated edge Alice -[knows]-> Bob {"weight":500}`
- **Error**: `Error: edge Alice -> Bob (knows) not found`

#### `(delNode :id "Bob")`
- **Success**: `Deleted node [Bob]`
- **Error**: `Error: node Bob not found`

#### `(delEdge :from "Alice" :to "Bob" :rel "knows")`
- **Success**: `Deleted edge Alice -[knows]-> Bob`
- **Error**: `Error: edge Alice -> Bob (knows) not found`

### 2. Node Queries

#### `(getNode :id <id>)`
- **Found**:
```text
[Bob] {"eyes":"green","hair":"brown"}
```
- **Not found**:
```text
Node not found
```

#### `(matchNodes :where (<props>))`
- **Matches**:
```text
Nodes (2):
  [Alice] {"hair":"blonde"}
  [Bob] {"eyes":"green","hair":"brown"}
```
- **Zero matches**:
```text
Nodes (0)
```

#### `(path :from <id1> :to <id2>)`
- **Path found**:
```text
Path (3 hops):
  [Bob] -> [Alice] -> [Charlie] -> [David]
```
- **No path exists**:
```text
No path found
```
- **Node doesn't exist**:
```text
Error: 'from' node Bob not found
```

#### `(neighbors :id <id> :depth <depth> ...)`
- **Matches**:
```text
Neighbors (2):
  [Alice] {"hair":"blonde"}
  [Charlie] {"hair":"brown"}
```
- **Zero neighbors**:
```text
Neighbors (0)
```

#### `(query <match> [<modifiers>...])`
- **Results**:
```text
Results (2):
  [Charlie] {"hair":"brown"}
  [David] {"hair":"brown"}
```
- **Zero results**:
```text
Results (0)
```

### 3. Edge Queries

#### `(getEdge :from <src> :to <tgt> :rel <rel>)`
- **Found**:
```text
Alice -[knows]-> Bob {"weight":10}
```
- **Not found**:
```text
Edge not found
```

#### `(matchEdges ...)`
- **Matches**:
```text
Edges (2):
  Alice -[knows]-> Bob {"weight":10}
  Bob -[knows]-> Alice {"weight":999}
```
- **Zero matches**:
```text
Edges (0)
```

### 4. Utility Commands

#### `(use :path <path>)`
- **Success**: `Using database at: <path>`

#### `(compact)`
- **Success**: `Database compacted successfully.`

#### `(dump)`
- **Output**:
```text
Nodes (1):
  [Bob] {"eyes":"green","hair":"brown"}
Edges (1):
  Bob -[knows]-> Alice {"weight":999}
```

#### `(execute :path <script>)`
- **Success**: Runs commands, prints each result/error, then: `Script executed successfully (12 commands)`

#### `(help)`
- **Success**: Prints list of available commands

#### `(exit)`
- Exits the CLI
