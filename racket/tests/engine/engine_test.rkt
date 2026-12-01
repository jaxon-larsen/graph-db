#lang racket

(require rackunit
         racket/file
         "../../src/engine/engine.rkt"
         "../../src/graph/model.rkt"
         "../../src/graph/storage.rkt")

(define tmp-dir (path->string (make-temporary-directory "graph-db-test-~a")))

(define seed-db
  (run-commands
   (open tmp-dir)
   (string-append
    "(addNode :id \"1\" :props (:test \"cat\" :tested 14.3 :testing false))"
    "(addNode :id \"2\" :props (:testing true))"
    "(addNode :id \"3\")"
    "(addNode :id \"deleteMe\")"
    "(addEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :props (:testing true))"
    "(addEdge :from \"1\" :to \"3\" :rel \"deleteMeToo\")")))

; addNode tests
(check-pred graph-db?
            (run-commands seed-db "(addNode :id \"a\" :props (:test 4 :testing \"car\"))")
            "addNode")

(check-pred graph-db?
            (run-commands seed-db "(addNode :id \"b\")")
            "addNode no props")

; addEdge tests
(check-pred graph-db?
            (run-commands seed-db "(addEdge :from \"1\" :to \"2\" :rel \"friend\" :props (:test 4 :testing false))")
            "addEdge")

(check-pred graph-db?
            (run-commands seed-db "(addEdge :from \"1\" :to \"2\" :rel \"friendly\")")
            "addEdge no props")

; updNode tests
(check-pred graph-db?
            (run-commands seed-db "(updNode :id \"1\" :props (:test 5 ) :del (:testing))")
            "updNode")

(check-pred graph-db?
            (run-commands seed-db "(updNode :id \"2\" :del (:testing))")
            "updNode no props")

(check-pred graph-db?
            (run-commands seed-db "(updNode :id \"1\" :props (:test 5 ))")
            "updNode no del")

; updEdge tests
(check-pred graph-db?
            (run-commands seed-db "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :props (:test 5) :del (:testing))")
            "updEdge")

(check-pred graph-db?
            (run-commands seed-db "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :del (:testing))")
            "updEdge no props")

(check-pred graph-db?
            (run-commands seed-db "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :props (:test 5))")
            "updEdge no del")

; delNode test
(check-pred graph-db?
            (run-commands seed-db "(delNode :id \"deleteMe\")")
            "delNode")

; delEdge test
(check-pred graph-db?
            (run-commands seed-db "(delEdge :from \"1\" :to \"3\" :rel \"deleteMeToo\")")
            "delEdge")

; matchNodes tests
(check-pred graph-db?
            (run-commands seed-db "(matchNodes :where (:testing true))")
            "matchNodes")

(check-pred graph-db?
            (run-commands seed-db "(matchNodes)")
            "match all nodes")

; getNode
(check-pred graph-db?
            (run-commands seed-db "(getNode :id \"3\")")
            "getNode")

; path test
(check-pred graph-db?
            (run-commands seed-db "(path :from \"1\" :to \"2\")")
            "path")

; neighbors test (standalone and modifier)
(check-pred graph-db?
            (run-commands seed-db "(neighbors :id \"1\" :depth 2)")
            "neighbors")

(check-pred graph-db?
            (run-commands seed-db "(query (getNode :id \"1\") (neighbors :depth 2 :direction \"both\"))")
            "neighbors modifier")

; compact test
(check-pred graph-db?
            (run-commands seed-db "(compact)")
            "compact")

; dump test
(check-pred graph-db?
            (run-commands seed-db "(dump)")
            "dump")

; Error tests
(check-exn #rx"Error unenclosed token"
           (lambda () (run-commands seed-db "addNode :id \"5\""))
           "no parens")

(check-exn #rx"Error invalid <command> name adNode"
           (lambda () (run-commands seed-db "(adNode :id \"5\")"))
           "invalid command")

(check-exn #rx"Error unexpected EOF"
           (lambda () (run-commands seed-db "(addNode :id \"5\""))
           "unexpected eol")

(check-exn #rx"Error expected :id <string>"
           (lambda () (run-commands seed-db "(addNode :id)"))
           "not enough args")

(check-exn #rx"Error unexpected keyword :from"
           (lambda () (run-commands seed-db "(addNode :id \"5\" :from \"6\")"))
           "incorrect arg")

(check-exn #rx"Error unexpected keyword :wrong"
           (lambda () (run-commands seed-db "(matchNodes :wrong (:a 1))"))
           "unexpected keyword")

(check-exn #rx"Error empty \\(<props>\\)"
           (lambda () (run-commands seed-db "(addNode :id \"5\" :props ())"))
           "empty props")

(check-exn #rx"Error expected <key> <value>"
           (lambda () (run-commands seed-db "(addNode :id \"5\" :props (:test))"))
           "missing props value")

(check-exn #rx"Error empty <command>"
           (lambda () (run-commands seed-db "()"))
           "empty command")

(check-exn #rx"Error expected <command>"
           (lambda () (run-commands seed-db "(:id \"5\")"))
           "no command name")

(check-exn #rx"Error too many arguments"
           (lambda () (run-commands seed-db "(addNode :id \"5\" :props (:test \"six\") :id \"1\")"))
           "too many args")

(check-exn #rx"Error :props or :del is required"
           (lambda () (run-commands seed-db "(updNode :id \"1\")"))
           "No del or props")

(check-exn #rx"Expected \\[<command>...\\]"
           (lambda () (run-commands seed-db ""))
           "No input")

(check-exn #rx"Error duplicate <key> :test"
           (lambda () (run-commands seed-db "(addNode :id \"5\" :props (:test true :test false))"))
           "Duplicate keys")

(delete-directory/files tmp-dir)
