#lang racket

(provide (struct-out node) ; Let other modules see these
         (struct-out edge)
         (struct-out graph-db)
         new-graph
         del-edge-from-list)

(struct node (id props) #:transparent) ; transparent: fields unhidden and interactable
(struct edge (source target rel props) #:transparent)
(struct graph-db (path nodes out-edges in-edges) #:transparent)

(define (new-graph path)
  (graph-db path (hash) (hash) (hash)))

; global helpers

(define (del-edge-from-list edges source target rel) ; moved here to avoid circular imports
  (filter-not (lambda (e)
                (and (equal? (edge-source e) source)
                     (equal? (edge-target e) target)
                     (equal? (edge-rel e) rel)))
              edges))