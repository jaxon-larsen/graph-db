#lang racket

(require "../parser/ast.rkt" "../parser/lexer.rkt" "../parser/token.rkt" "../parser/parser.rkt" "../graph/traversal.rkt" "../graph/crud.rkt" "../graph/format.rkt" "../graph/storage.rkt")

(provide run-command run-commands process-command (struct-out cmd-result))

(struct cmd-result (nodes edges status db))

; Run a command on the db and return cmd-result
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

; Parse str and run all commands then return updated db
(define (run-commands db str)
  (let* ([tkns (tokenize str)]
         [ast-list (parse tkns 0)])
    (if (= (length ast-list) 0)
        (error "Expected [<command>...]")
        (run-ast-list db ast-list))))

; Parse str and run 1 command error if more than 1 then return updated db
(define (process-command db str)
  (let* ([tkns (tokenize str)]
         [ast-list (parse tkns 0)]
         [count (length ast-list)])
    (match ast-list
      [(list) (error "Expected [<command>...]")]
      [(list cmd) (run-command db cmd)]
      [else (error (format "Expected 1 <command> got ~a" count))])))

; Loop through ast-list and run each command then return the updated db
(define (run-ast-list db ast-list)
  (match ast-list
    [(list) db]
    [(cons first rest) (let ([new-db (cmd-result-db (run-command db first))])
                         (run-ast-list new-db rest))]))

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
        (let ([new-db (add-node db id props)])
          (cmd-result #f #f (format "Added node [~a]" id) new-db))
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
        (let ([new-db (add-edge db from to rel props)])
          (cmd-result #f #f (format "Added edge ~a -[~a]-> ~a" from rel to) new-db))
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
            (let ([new-db (upd-node db id props del-keys)])
              (cmd-result #f #f (format "Updated node ~a" (format-node (get-node new-db id))) new-db))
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
            (let ([new-db (upd-edge db from to rel props del-keys)])
              (cmd-result #f #f (format "Updated edge ~a" (format-edge (get-edge new-db from to rel))) new-db))
            (error "Error :props or :del is required"))
        (error "Error too many arguments"))))

; Validate args and run delNode
(define (run-del-node db node)
  (let ([id (get-key-value-string node ":id")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id"))
             (<= (length children) 3))
        (let ([new-db (del-node db id)])
          (cmd-result #f #f (format "Deleted node [~a]" id) new-db))
        (error "Error too many arguments"))))

; Validate args and run delEdge
(define (run-del-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel"))
             (<= (length children) 7))
        (let ([new-db (del-edge db from to rel)])
          (cmd-result #f #f (format "Deleted edge ~a -[~a]-> ~a" from to rel) new-db))
        (error "Error too many arguments"))))

; Validate args and run matchNodes
(define (run-match-nodes db node [source #f])
  (let ([where (get-props node ":where")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":where"))
             (<= (length children) 3))
        (let ([nodes (match-nodes db source where)])
          (cmd-result nodes #f (format-node-list nodes) db))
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
        (let ([edges (match-edges db from to rel where)])
          (cmd-result #f edges (format-edge-list edges) db))
        (error "Error too many arguments"))))

; Validate args and run getNode
(define (run-get-node db node)
  (let ([id (get-key-value-string node ":id")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":id"))
             (<= (length children) 3))
        (let ([node (get-node db id)])
          (cmd-result node #f (format-node node) db))
        (error "Error too many arguments"))))

; Validate args and run getEdge
(define (run-get-edge db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [rel (get-key-value-string node ":rel")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to" ":rel"))
             (<= (length children) 7))
        (let ([edge (get-edge db from to rel)])
          (cmd-result #f edge (format-edge edge) db))
        (error "Error too many arguments"))))

; Validate args and run path
(define (run-path db node)
  (let ([from (get-key-value-string node ":from")]
        [to (get-key-value-string node ":to")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":from" ":to"))
             (<= (length children) 5))
        (let ([nodes (shortest-path db from to)])
          (cmd-result nodes #f (format-path nodes) db))
        (error "Error too many arguments"))))

; Validate args and run neighbors
(define (run-neighbors db node [source #f])
  (let* ([id (get-key-value-string node ":id")]
         [depth (or (get-key-value-int node ":depth") 1)]
         [direction (or (get-key-value-string node ":direction") "both")]
         [rel (or (get-key-value-string node ":rel") "")]
         [children (list-node-children node)]
         [start-nodes (if source ; check if a source is provided
                          source ; if yes, it got its nodes from a query pipeline
                          (let ([n (and id (get-node db id))]) ; if not, look up node by :id
                            (if n
                                (list n)
                                (error 'neighbors "node ~a not found" id))))])
    (if (and (validate-keywords children (list ":id" ":depth" ":direction" ":rel"))
             (<= (length children) 9))
        (let ([nodes (neighbors db start-nodes direction rel depth)])
          (cmd-result nodes #f (format-neighbors nodes) db))
        (error "Error too many arguments"))))

; Validate args and run query
(define (run-query db node)
  (match node
    [(list-node (list)) (error "Error empty <command>")]
    [(list-node (list (sym-node "query"))) (error "Error expected <match command> in <query command>")]
    [(list-node (list* (sym-node "query") cmd modifiers))
     (match cmd
       [(list-node (list* (sym-node cmd-type) _))
        (if (member cmd-type (list "getNode" "matchNodes" "path" "neighbors"))
            (let ([nodes (query-modify db modifiers (let ([first-match (cmd-result-nodes (run-command db cmd))])
                                                      (if (list? first-match)
                                                          first-match
                                                          (list first-match))))])
              (cmd-result nodes #f (format-results nodes) db))                                                                                 
              (error "Error expected <match command> in <query command>"))]
[else (error "Error unenclosed token")])]
[else (error "Error invalid <query command>")]))


(define (query-modify db modifiers nodes)
  (match modifiers
    [(list) nodes]
    [(list* mod modifiers) (match mod
                             [(list-node (list* (sym-node "matchNodes") args)) (match (run-match-nodes db mod nodes)
                                                                                 [(cmd-result nodes _ _ _) (query-modify db modifiers nodes)])]
                             [(list-node (list* (sym-node "neighbors") args)) (match (run-neighbors db mod nodes)
                                                                                [(cmd-result nodes _ _ _) (query-modify db modifiers nodes)])]
                             [(list-node (list* (sym-node name) args)) (error (format "Error invalid <modifier command> ~a" name))]
                             [else (error "Error expected <modifier command> in <query command>")])]))

; Validate args and run compact
(define (run-compact db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (begin (compact db)
             (cmd-result #f #f "Database compacted successfully." db))))

; Validate args and run use
(define (run-use db node)
  (let ([path (get-key-value-string node ":path")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":path"))
             (<= (length children) 3))
        (let ([new-db (open path)])
          (cmd-result #f #f (format "Using database at: ~a" path) new-db))
        (error "Error too many arguments"))))

; Validate args and run execute
(define (run-execute db node)
  (let ([path (get-key-value-string node ":path")]
        [children (list-node-children node)])
    (if (and (validate-keywords children (list ":path"))
             (<= (length children) 3))
        (if (file-exists? path)
            (cmd-result #f #f (format "Running file ~a..." path) (run-commands db (file->string path)))
            (error (format "Error unable to open file ~a" path)))
        (error "Error too many arguments"))))

; Validate args and run dump
(define (run-dump db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (let-values ([(nodes edges) (dump db)])
        (cmd-result nodes edges (format "~a\n~a" (format-node-list nodes) (format-edge-list edges)) db))))

; Validate args and run wipe
(define (run-wipe db node)
  (if (> (length (list-node-children node)) 1)
      (error "Error too many arguments")
      (let ([new-db (wipe db)])
        (cmd-result #f #f "DESTROYED IT ALL" new-db))))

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


; Get value and return it or false
(define (get-key-value-string node key-name)
  (match (with-handlers ([exn:fail? (lambda (_) (error (format "Error expected ~a <string>" key-name)))])
           (find-key node key-name 0))
    [(string-node str) str]
    [#f #f]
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
