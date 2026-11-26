#lang racket

(require "./src/engine/engine.rkt" "./src/graph/storage.rkt")

; Run REPL
(define (run-repl)
  (displayln "Welcome to the Graph DB CLI! Get started with (help).")
  (with-handlers ([exn:break?
                   (lambda (_e)
                     (newline)
                     (exit 0))])
    (repl-loop (open "db"))))

; Handle looping for repl
(define (repl-loop db)
  (define result (read-one-command db))
  (cond [(cmd-result? result)
         (when (non-empty-string? (cmd-result-status result)) ; when command runs
           (displayln (cmd-result-status result))) ; print message
         (repl-loop (cmd-result-db result))] ; use new db
        [else (repl-loop db)])) ; use unchanged db

; Run a single command
(define (read-one-command db [acc ""])
  (display (if (string=? acc "")
               "graph> "
               "    -> "))
  (flush-output)
  (define input (read-line (current-input-port) 'any))
  (cond
    [(string=? input "") (read-one-command db acc)]
    [(string=? (string-trim input) "(exit)") (exit 0)]
    [(string=? (string-trim input) "(help)") (displayln "Available commands:
REPL:
        (help)					Output commands
        (exit)					Exit the CLI
Database:
        (use :path <dir>)		Open or create a database
        (execute :path <file>)	Run the file
        (compact)				Clean up dead nodes and edges
        (dump)					Print all nodes and edges
Mutations:
        (addNode :id <identifier> :props (<props>))
        (addEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>))
        (updNode :id <identifier> :props (<props>) :del (<keys>))
        (updEdge :from <identifier 1> :to <identifier 2> :rel <relation> :props (<props>) :del (<keys>))
        (delNode :id <identifier>)
        (delEdge :from <identifier 1> :to <identifier 2> :rel <relation>)
Queries:
        (matchNodes :where (<props>))
        (getNode :id <identifier>)
        (matchEdges :from <identifier 1> :to <identifier 2> :rel <relation> :where (<props>))
        (getEdge :from <identifier 1> :to <identifier 2> :rel <relation>)
        (path :from <identifier 1> :to <identifier 2>)
        (neighbors :id <identifier> :depth <depth> :direction <\"in\"|\"out\"|\"both\"> :rel <relation>)
        (query <match command> [<modifier>...])
                                ")]
    [else (with-handlers ([exn:fail?
                           (lambda (e)
                             (define msg (exn-message e))
                             (if (regexp-match? #rx"Error unexpected EOF" msg)
                                 (read-one-command db (string-append acc "\n" input))
                                 (displayln msg)))])
            (process-command db (string-append acc "\n" input)))]))

(run-repl)