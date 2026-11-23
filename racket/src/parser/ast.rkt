#lang racket

; AST nodes
(provide (struct-out list-node)
         (struct-out sym-node)
         (struct-out keyword-node)
         (struct-out string-node)
         (struct-out number-node)
         (struct-out boolean-node))

(struct list-node (children) #:transparent)

(struct sym-node (value) #:transparent)

(struct keyword-node (value) #:transparent)

(struct string-node (value) #:transparent)

(struct number-node (value) #:transparent)

(struct boolean-node (value) #:transparent)