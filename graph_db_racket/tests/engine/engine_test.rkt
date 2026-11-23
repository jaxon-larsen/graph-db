#lang racket

(require rackunit "../../src/engine/engine.rkt")

; addNode tests
(check-equal? (run-commands empty "(addNode :id \"a\" :props (:test 4 :testing \"car\"))")
              (void)
              "addNode")

(check-equal? (run-commands empty "(addNode :id \"b\")")
              (void)
              "addNode no props")

; addEdge tests
(check-equal? (run-commands empty "(addEdge :from \"1\" :to \"2\" :rel \"friend\" :props (:test 4 :testing false))")
              (void)
              "addEdge")

(check-equal? (run-commands empty "(addEdge :from \"1\" :to \"2\" :rel \"friendly\")")
              (void)
              "addEdge no props")

; updNode tests
(check-equal? (run-commands empty "(updNode :id \"1\" :props (:test 5 ) :del (:testing))")
              (void)
              "updNode")

(check-equal? (run-commands empty "(updNode :id \"1\" :del (:testing))")
              (void)
              "updNode no props")

(check-equal? (run-commands empty "(updNode :id \"1\" :props (:test 5 ))")
              (void)
              "updNode no del")

; updEdge tests
(check-equal? (run-commands empty "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :props (:test 5) :del (:testing))")
              (void)
              "updEdge")

(check-equal? (run-commands empty "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :del (:testing))")
              (void)
              "updEdge no props")

(check-equal? (run-commands empty "(updEdge :from \"1\" :to \"2\" :rel \"aquaintance\" :props (:test 5))")
              (void)
              "updEdge no del")

; delNode test
(check-equal? (run-commands empty "(delNode :id \"deleteMe\")")
             (void)
             "delNode")

; delEdge test
(check-equal? (run-commands empty "(delEdge :from \"1\" :to \"3\" :rel \"deleteMeToo\")")
              (void)
              "delEdge")

; matchNodes tests
(check-equal? (run-commands empty "(matchNodes :where (:testing true))")
              (void)
              "matchNodes")

(check-equal? (run-commands empty "(matchNodes)")
              (void)
              "match all nodes")

; getNode
(check-equal? (run-commands empty "(getNode :id \"3\")")
              (void)
              "getNode")

; path test
(check-equal? (run-commands empty "(path :from \"1\" :to \"2\")")
              (void)
              "path")

; neighbors test
(check-equal? (run-commands empty "(neighbors :id \"1\" :depth 2)")
              (void)
              "neighbors")

; compact test
(check-equal? (run-commands empty "(compact)")
              (void)
              "compact")

; dump test
(check-equal? (run-commands empty "(dump)")
              (void)
              "dump")

; Error tests
(check-exn #rx"Error unenclosed token"
           (lambda () (run-commands empty "addNode :id \"5\""))
           "no parens")

(check-exn #rx"Error invalid <command> name adNode"
           (lambda () (run-commands empty "(adNode :id \"5\")"))
           "invalid command")

(check-exn #rx"Error unexpected EOF"
           (lambda () (run-commands empty "(addNode :id \"5\""))
           "unexpected eol")

(check-exn #rx"Error expected :id <string>"
           (lambda () (run-commands empty "(addNode :id)"))
           "not enough args")

(check-exn #rx"Error unexpected keyword :from"
           (lambda () (run-commands empty "(addNode :id \"5\" :from \"6\")"))
           "incorrect arg")

(check-exn #rx"Error unexpected keyword :wrong"
           (lambda () (run-commands empty "(matchNodes :wrong (:a 1))"))
           "unexpected keyword")

(check-exn #rx"Error empty \\(<props>\\)"
           (lambda () (run-commands empty "(addNode :id \"5\" :props ())"))
           "empty props")

(check-exn #rx"Error expected <key> <value>"
           (lambda () (run-commands empty "(addNode :id \"5\" :props (:test))"))
           "missing props value")

(check-exn #rx"Error empty <command>"
           (lambda () (run-commands empty "()"))
           "empty command")

(check-exn #rx"Error expected <command>"
           (lambda () (run-commands empty "(:id \"5\")"))
           "no command name")

(check-exn #rx"Error too many arguments"
           (lambda () (run-commands empty "(addNode :id \"5\" :props (:test \"six\") :id \"1\")"))
           "too many args")

(check-exn #rx"Error :props or :del is required"
           (lambda () (run-commands empty "(updNode :id \"1\")"))
           "No del or props")

(check-exn #rx"Expected \\[<command>...\\]"
           (lambda () (run-commands empty ""))
           "No input")

(check-exn #rx"Error duplicate <key> :test"
           (lambda () (run-commands empty "(addNode :id \"5\" :props (:test true :test false))"))
           "Duplicate keys")


