#lang scribble/manual
@require[@for-label[graph_db_racket
                    racket/base]]

@title{CS 4450 Graph Database (Racket)}
@author{Joshua Slaugh and Jaxon Larsen}

@defmodule[graph_db_racket]

@section{Graph Model and CRUD}

@defstruct[node ([id string?] [props hash?])]{
  Node ID and properties.
}

@defstruct[edge ([source string?] [target string?] [rel string?] [props hash?])]{
  Directed edge with source, target, relationship, and properties.
}

@defstruct[graph-db ([path string?] [nodes hash?] [out-edges hash?] [in-edges hash?])]{
  Graph filesystem path, node id:Node map, and out/in edge maps.
}

@defproc[(new-graph [path string?]) graph-db?]{
  Creates a new GraphDB.
}

@defproc[(add-node [db graph-db?] [id string?] [props hash?]) graph-db?]{
  Appends a new node to memory and storage.
}

@defproc[(add-edge [db graph-db?] [source string?] [target string?] [rel string?] [props hash?]) graph-db?]{
  Appends a new edge to memory and storage.
}

@defproc[(upd-node [db graph-db?] [id string?] [props hash?] [del-keys (listof string?)]) graph-db?]{
  Updates node in memory and storage.
}

@defproc[(upd-edge [db graph-db?] [source string?] [target string?] [rel string?] [props hash?] [del-keys (listof string?)]) graph-db?]{
  Updates edge in memory and storage.
}

@section{Storage and Persistence}

@defproc[(open [path string?]) graph-db?]{
  Replays instructions in @filepath{nodes.wal} and @filepath{edges.wal} to update memory.
}

@defproc[(compact [db graph-db?]) graph-db?]{
  Writes live memory to files to remove tombstones and stale updates.
}

@defproc[(wipe [db graph-db?]) graph-db?]{
  Wipes the graph completely.
}

@section{Traversals and Formatting}

@defproc[(get-node [db graph-db?] [id string?]) (or/c node? #f)]{
  Gets a node.
}

@defproc[(get-edge [db graph-db?] [source string?] [target string?] [rel string?]) (or/c edge? #f)]{
  Gets an edge.
}

@defproc[(match-nodes [db graph-db?] [source (or/c (listof node?) #f)] [where hash?]) (listof node?)]{
  Returns all nodes matching where, checking in source if provided, otherwise the whole db.
}

@defproc[(match-edges [db graph-db?] [source (or/c string? #f)] [target (or/c string? #f)] [rel (or/c string? #f)] [where hash?]) (listof edge?)]{
  Returns edges that match the source, target, relationship, and props.
}

@defproc[(neighbors [db graph-db?] [source (listof node?)] [direction string?] [rel (or/c string? #f)] [depth exact-nonnegative-integer?]) (listof node?)]{
  Implements BFS, starting at @racket[source], for @racket[depth] hops.
}

@defproc[(shortest-path [db graph-db?] [from string?] [to string?]) (listof node?)]{
  Executes BFS and returns the shortest path.
}

@defproc[(dump [db graph-db?]) (values (listof node?) (listof edge?))]{
  Returns the full graph.
}

@section{Parser and Lexer}

@defstruct[token ([type symbol?] [value string?])]{
  Lexical token.
}

@defproc[(tokenize [str string?]) (listof token?)]{
  Tokenizes input string.
}

@defproc[(parse [tokens (listof token?)] [idx exact-nonnegative-integer?]) (listof any/c)]{
  Parses tokens into AST nodes.
}

@defproc[(parse-expression [tokens (listof token?)]) any/c]{
  Parses a single expression from tokens.
}

@section{Execution Engine}

@defstruct[cmd-result ([nodes (listof node?)] [edges (listof edge?)] [status (or/c string? #f)] [db graph-db?])]{
  Command execution result.
}

@defproc[(run-command [db graph-db?] [node any/c]) cmd-result?]{
  Evaluates an AST node and sends its args to the correct function.
}

@defproc[(run-commands [db graph-db?] [input string?]) graph-db?]{
  Splits, parses, and executes a command string.
}

@defproc[(process-command [db graph-db?] [input string?]) cmd-result?]{
  Processes a single command string.
}
