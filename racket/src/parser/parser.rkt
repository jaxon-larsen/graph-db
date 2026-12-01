#lang racket

(require "./token.rkt" "./ast.rkt")

; Provides parse parse-expression
(provide parse parse-expression)

; Parses a list of token into a list of AST nodes
(define (parse tokens idx)
  (if (= idx (length tokens))
      empty
      (let-values ([(node next-pos) (parse-node tokens idx)])
        (cons node (parse tokens next-pos)))))

; Parse a list of token into the next AST
(define (parse-expression tokens)
  (let-values ([(node next-pos) (parse-node tokens 0)])
    (if (= next-pos (length tokens))
        node
        (error "Error unexpected token"))))

; Parses a list of token into the next AST node and return next pos
(define (parse-node tokens idx)
  (if (< idx (length tokens))
      (match (list-ref tokens idx)
        [(token 'lparen _) (let-values ([(children next-pos) (parse-node-list tokens (+ idx 1))])
                             (values (list-node children) next-pos))]
        [(token 'rparen _) (error "Error unexpected token ')' without matching '('")]
        [(token 'sym v) (values (sym-node v) (+ idx 1))]
        [(token 'keyword v) (values (keyword-node v) (+ idx 1))]
        [(token 'string v) (values (string-node v) (+ idx 1))]
        [(token 'number v) (values (number-node v) (+ idx 1))]
        [(token 'boolean v) (values (boolean-node v) (+ idx 1))])
      (error "Error unexpected EOF")))

; Parses the next list token and returns it and the next pos
(define (parse-node-list tokens idx)
  (if (< idx (length tokens))
      (match (list-ref tokens idx)
        [(token 'lparen _) (let-values ([(node next-pos) (parse-node tokens idx)])
                             (let-values ([(rest end-pos) (parse-node-list tokens next-pos)])
                               (values (cons node rest) end-pos)))]
        [(token 'rparen _) (values empty (+ idx 1))]
        [(token 'sym v) (let-values ([(rest next-pos) (parse-node-list tokens (+ idx 1))])
                          (values (cons (sym-node v) rest) next-pos))]
        [(token 'keyword v) (let-values ([(rest next-pos) (parse-node-list tokens (+ idx 1))])
                              (values (cons (keyword-node v) rest) next-pos))]
        [(token 'string v) (let-values ([(rest next-pos) (parse-node-list tokens (+ idx 1))])
                             (values (cons (string-node v) rest) next-pos))]
        [(token 'number v) (let-values ([(rest next-pos) (parse-node-list tokens (+ idx 1))])
                             (values (cons (number-node v) rest) next-pos))]
        [(token 'boolean v) (let-values ([(rest next-pos) (parse-node-list tokens (+ idx 1))])
                              (values (cons (boolean-node v) rest) next-pos))])
      (error "Error unexpected EOF")))
