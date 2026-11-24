#lang racket

(provide (struct-out node) ; Let other modules see these
         (struct-out edge)
         (struct-out graph-db)
         new-graph)

(struct node (id props) #:transparent) ; transparent: fields unhidden and interactable
(struct edge (source target rel props) #:transparent)
(struct graph-db (path nodes out-edges in-edges) #:transparent)

(define (new-graph path)
  (graph-db path (hash) (hash) (hash)))