#lang racket

(require "../parser/ast.rkt" "../parser/lexer.rkt" "../parser/token.rkt" "../parser/parser.rkt")

(provide run-command run-commands process-command (struct-out cmd-result))

(struct cmd-result (nodes edges status db))


; Run a command on the db and return the nodes, edges, and status
(define (run-command db node)
  (match node
    [(list-node (list)) (error "Error empty <command>")]
    [(list-node (cons command args)) (match command
                                       [(sym-node command-name) (match command-name
                                                                  ["addNode" (run-add-node db node)]
                                                                  ["addEdge" (run-add-edge db node)]
                                                                  ["updNode" (run-upd-node db node)]
                                                                  ["updEdge" (run-upd-edge db node)]
                                                                  ["delNode" (run-del-node db node)]
                                                                  ["delEdge" (run-del-edge db node)]
                                                                  ["matchNodes" (run-match-nodes db node)]
                                                                  ["matchEdges" (run-match-edges db node)]
                                                                  ["getNode" (run-get-node db node)]
                                                                  ["getEdge" (run-get-edge db node)]
                                                                  ["path" (run-path db node)]
                                                                  ["neighbors" (run-neighbors db node)]
                                                                  ["query" (run-query db node)]
                                                                  ["compact" (run-compact db node)]
                                                                  ["use" (run-use db node)]
                                                                  ["execute" (run-execute db node)]
                                                                  ["dump" (run-dump db node)]
                                                                  ["wipe" (run-wipe db node)]
                                                                  [else (error (format "Error invalid <command> name ~a" command-name))])]
                                       [else (error "Error expected <command>")])]
    [else (error "Error unenclosed token")]))

; Parse str and run all commands
(define (run-commands db str)
  (let* ([tkns (tokenize str)]
         [ast-list (parse tkns 0)])
    (if (= (length ast-list) 0)
        (error "Expected [<command>...]")
        (run-ast-list db ast-list))))

; Parse str and run 1 command error if more than 1
(define (process-command db str)
  (let* ([tkns (tokenize str)]
         [ast-list (parse tkns 0)]
         [count (length ast-list)])
    (match count
      [0 (error "Expected [<command>...]")]
      [1 (run-ast-list db ast-list)]
      [else (error (format "Expected 1 <command> got ~a" count))])))

; Loop through ast-list and run each command
(define (run-ast-list db ast-list)
  (match ast-list
    [(list) (void)]
    [(cons first rest) (run-command db first)
                       (run-ast-list db rest)]))

; Return a new db to use
(define (use path)
  (display "use"))

; Open file and run it
(define (execute path)
  (display "execute"))

; Command functions

; Validate args and run addNode
(define (run-add-node db node)
  (let ([id (get-key-value-string node ":id")]
        [props (get-props node ":props")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id" ":props"))
             (<= (length children) 5))
        (display "addNode")
        (error "Error too many arguments"))))

; Validate args and run addEdge
(define (run-add-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [props (get-props node ":props")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel" ":props"))
             (<= (length children) 9))
        (display "addEdge")
        (error "Error too many arguments"))))

; Validate args and run updNode
(define (run-upd-node db node)
  (let ([id (get-key-value-string node ":id")]
        [props (get-props node ":props")]
        [del-keys (get-keys node ":del")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id" ":props" ":del"))
             (<= (length children) 7))
        (if (or props del-keys)
            (display "updNode")
            (error "Error :props or :del is required"))
        (error "Error too many arguments"))))

; Validate args and run updEdge
(define (run-upd-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [props (get-props node ":props")]
        [del-keys (get-keys node ":del")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel" ":props" ":del"))
             (<= (length children) 11))
        (if (or props del-keys)
            (display "updEdge")
            (error "Error :props or :del is required"))
        (error "Error too many arguments"))))

; Validate args and run delNode
(define (run-del-node db node)
  (let ([id (get-key-value-string node ":id")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id"))
             (<= (length children) 3))
        (display "delNode")
        (error "Error too many arguments"))))

; Validate args and run delEdge
(define (run-del-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel"))
             (<= (length children) 7))
        (display "delEdge")
        (error "Error too many arguments"))))

; Validate args and run matchNodes
(define (run-match-nodes db node)
  (let ([where (get-props node ":where")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":where"))
             (<= (length children) 3))
        (display "matchNodes")
        (error "Error too many arguments"))))

; Validate args and run matchEdges
(define (run-match-edges db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [where (get-props node ":where")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel" ":where"))
             (<= (length children) 9))
        (display "matchEdges")
        (error "Error too many arguments"))))

; Validate args and run getNode
(define (run-get-node db node)
  (let ([id (get-key-value-string node ":id")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id"))
             (<= (length children) 3))
        (display "getNode")
        (error "Error too many arguments"))))

; Validate args and run getEdge
(define (run-get-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel"))
             (<= (length children) 7))
        (display "getEdge")
        (error "Error too many arguments"))))

; Validate args and run path
(define (run-path db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to"))
             (<= (length children) 5))
        (display "path")
        (error "Error too many arguments"))))

; Validate args and run neighbors
(define (run-neighbors db node)
  (let ([id (get-key-value-string node ":id")]
        [depth (get-key-value-int node ":depth")]
        [direction (get-key-value-string node ":direction")]
        [rel (get-key-value-string node ":rel")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id" ":depth" ":direction" ":rel"))
             (<= (length children) 9))
        (display "neighbors")
        (error "Error too many arguments"))))

; Validate args and run query
(define (run-query db node)
  (display "query"))

; Validate args and run compact
(define (run-compact db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (display "compact")))

; Validate args and run use
(define (run-use db node)
  (let ([path (get-key-value-string node ":path")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":path"))
             (<= (length children) 3))
        (display "use")
        (error "Error too many arguments"))))

; Validate args and run execute
(define (run-execute db node)
  (let ([path (get-key-value-string node ":path")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":path"))
             (<= (length children) 3))
        (display "execute")
        (error "Error too many arguments"))))

; Validate args and run dump
(define (run-dump db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (display "dump")))

; Validate args and run wipe
(define (run-wipe db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (display "wipe")))

; Helper functions

; true if node is a list-node with children
(define (is-command node)
  (match node
    [(list-node children) (not (empty? children))]
    [else #f]))

; true if node is a string-node number-node boolean-node
(define (is-value? node)
  (match node
    [(string-node _) #t]
    [(number-node _) #t]
    [(boolean-node _) #t]
    [else #f]))

; key-name if is a keyword-node else false
(define (get-key-name node)
  (match node
    [(keyword-node key-name) key-name]
    [else #f]))

; return value or error
(define (get-value node)
  (match node
    [(string-node str) str]
    [(number-node v) (get-number v)]
    [(boolean-node bool) (match bool
                           ["true" #t]
                           ["false" #f]
                           [else (error "Error invalid boolean value")])]
    [else (error "Error expected <value>")]))

; return true if all values in allowed
(define (validate-keywords args allowed)
  (match args
    [(list) #t]
    [(cons (keyword-node key) rest) (if (member key allowed)
                                        (validate-keywords rest allowed)
                                        (error (format "Error unexpected keyword ~a" key)))]
    [(cons first rest) (validate-keywords rest allowed)]))
  

; Search for key-name value in node and return node or false
(define (find-key node key-name idx)
  (let ([children (list-node-children node)])
    (cond
      [(not (is-command node)) (error "Error empty <command>")]
      [(>= idx (length children)) #f]
      [(equal? (get-key-name (list-ref children idx)) key-name) (if (< (+ idx 1) (length children))
                                                                    (list-ref children (+ idx 1))
                                                                    (error (format "Error expected ~a <value>" key-name)))]
      [else (find-key node key-name (+ idx 1))])))


; Get value and return it or empty string
(define (get-key-value-string node key-name)
  (match (with-handlers ([exn:fail? (lambda (_) (error (format "Error expected ~a <string>" key-name)))])
                         (find-key node key-name 0))
    [(string-node str) str]
    [#f ""]
    [else (error "Error expected <string>")]))

; Get value and return it or 0
(define (get-key-value-int node key-name)
  (match (with-handlers ([exn:fail? (lambda (_) (error (format "Error expected ~a int" key-name)))])
                         (find-key node key-name 0))
    [(number-node v) (let ([i (get-number v)])
                       (if (exact-integer? i)
                           i
                           (error "Error expected <int>")))]
    [#f 0]
    [else (error "Error expected <int>")]))

; Get value and return props
(define (get-props node key-name)
  (match (find-key node key-name 0)
    [(list-node children) (if (empty? children)
                              (error "Error empty (<props>)")
                              (nodes->props children 0 (hash)))]
    [#f #f]
    [else (error "Error expected (<props>)")]))

; Get value and return keys
(define (get-keys node key-name)
  (match (find-key node key-name 0)
    [(list-node children) (if (empty? children)
                              (error "Error empty (<keys>)")
                              (nodes->keys children 0 (list)))]
    [#f #f]
    [else (error "Error expected (<keys>)")]))

; Convert a string to a number
(define (get-number str)
  (or (string->number str) (error "Error unable to parse <number>")))

; Convert a list of nodes to props
(define (nodes->props nodes idx acc)
  (cond
    [(>= idx (length nodes)) acc]
    [(>= (+ idx 1) (length nodes)) (error "Error expected <key> <value>")]
    [else (match (list-ref nodes idx)
            [(keyword-node key) (if (hash-has-key? acc key)
                                    (error (format "Error duplicate <key> ~a" key))
                                    (match (list-ref nodes (+ idx 1))
                                      [(not (? is-value?)) (error "Error expected <value>")]
                                      [else (nodes->props nodes (+ idx 2) (hash-set acc key (get-value (list-ref nodes (+ idx 1)))))]))]
            [else (error "Error expected <key>")])]))
  
; Convert a list of nodes to keys in reverse
(define (nodes->keys nodes idx acc)
  (if (>= idx (length nodes))
      acc
      (match (list-ref nodes idx)
        [(keyword-node key) (nodes->keys nodes (+ idx 1) (cons key acc))]
        [else (error "Error expected <key>")])))
