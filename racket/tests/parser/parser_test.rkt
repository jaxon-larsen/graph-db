#lang racket

(require rackunit "../../src/parser/parser.rkt" "../../src/parser/ast.rkt" "../../src/parser/token.rkt")

(check-equal? (parse (list (token 'lparen "(")
                           (token 'sym "addNode")
                           (token 'keyword ":id")
                           (token 'number "123")
                           (token 'rparen ")")) 0)
              (list (list-node (list (sym-node "addNode") (keyword-node ":id") (number-node "123"))))
              "Basic single expression list")

(check-equal? (parse (list (token 'lparen "(")
                           (token 'sym "dump")
                           (token 'rparen ")")
                           (token 'lparen "(")
                           (token 'sym "addNode")
                           (token 'keyword ":id")
                           (token 'number "123")
                           (token 'rparen ")")) 0)
              (list (list-node (list (sym-node "dump"))) (list-node (list (sym-node "addNode") (keyword-node ":id") (number-node "123"))))
              "multiple top-level expressions with nested lists")

(check-exn exn:fail?
           (lambda () (parse (list (token 'rparen ")")) 0))
           "Error on unexpected closing parenthesis at root level")

(check-exn exn:fail?
           (lambda () (parse (list (token 'lparen "("))) 0)
           "Unexpected EOF")



                           