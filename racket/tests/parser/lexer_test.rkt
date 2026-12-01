#lang racket

(require rackunit "../../src/parser/lexer.rkt" "../../src/parser/token.rkt")


(check-equal? (tokenize "(addNode :id 123)")
              (list (token 'lparen "(")
                    (token 'sym "addNode")
                    (token 'keyword ":id")
                    (token 'number "123")
                    (token 'rparen ")"))
              "Basic command")

(check-equal? (tokenize "(query
    (matchNodes :where (:key \"val\"))
    (filter :where (:key \"val\"))
    (return :props (:key))
)")
              (list (token 'lparen "(")
                    (token 'sym "query")
                    (token 'lparen "(")
                    (token 'sym "matchNodes")
                    (token 'keyword ":where")
                    (token 'lparen "(")
                    (token 'keyword ":key")
                    (token 'string "val")
                    (token 'rparen ")")
                    (token 'rparen ")")
                    (token 'lparen "(")
                    (token 'sym "filter")
                    (token 'keyword ":where")
                    (token 'lparen "(")
                    (token 'keyword ":key")
                    (token 'string "val")
                    (token 'rparen ")")
                    (token 'rparen ")")
                    (token 'lparen "(")
                    (token 'sym "return")
                    (token 'keyword ":props")
                    (token 'lparen "(")
                    (token 'keyword ":key")
                    (token 'rparen ")")
                    (token 'rparen ")")
                    (token 'rparen ")"))
              "Query command")

(check-equal? (tokenize "(matchNodes :where (:name \"Alice\\nSmith\" :age 30))")
                        (list (token 'lparen "(")
                              (token 'sym "matchNodes")
                              (token 'keyword ":where")
                              (token 'lparen "(")
                              (token 'keyword ":name")
                              (token 'string "Alice\nSmith")
                              (token 'keyword ":age")
                              (token 'number "30")
                              (token 'rparen ")")
                              (token 'rparen ")"))
                        "Token escape test")

(check-exn exn:fail?
           (lambda () (tokenize "(matchNodes :where (:name \"Alice\\wSmith\" :age 30))"))
           "TokenString bad escape test")

(check-exn exn:fail?
             (lambda () (tokenize "(matchNodes :where (:name \"Alice\\nSmith\\\" :age 30))"))
             "TokenString incomplete escape test")

(check-exn exn:fail?
           (lambda () (tokenize "(matchNodes :where (:name \"Alice :age 30))"))
           "TokenString EOL test")

(check-equal? (tokenize "(matchNodes :where (:TokenNumber -0.37))")
              (list (token 'lparen "(")
                    (token 'sym "matchNodes")
                    (token 'keyword ":where")
                    (token 'lparen "(")
                    (token 'keyword ":TokenNumber")
                    (token 'number "-0.37")
                    (token 'rparen ")")
                    (token 'rparen ")"))
              "TokenNumber test")

(check-exn exn:fail?
           (lambda () (tokenize "(matchNodes :where (:TokenNumber -.37))"))
           "TokenNumber test bad .")

(check-exn exn:fail?
           (lambda () (tokenize "(matchNodes :where (:TokenNumber -0.3.7))"))
           "TokenNumber test too many dots")




