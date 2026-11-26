#lang racket
(require "./model.rkt" "./storage.rkt")

(provide format-node
         format-edge
         format-node-list
         format-edge-list
         format-path
         format-neighbors
         format-results)

(define (format-node n)
  (if (not n)
      "Node not found"
      (format "[~a] ~a" (node-id n) (props->json (node-props n)))))

(define (format-edge e)
  (if (not e)
      "Edge not found"
      (format "~a -[~a]-> ~a ~a"
              (edge-source e)
              (edge-rel e)
              (edge-target e)
              (props->json (edge-props e)))))

(define (format-labeled-nodes label nodes)
  (if (null? nodes)
      (format "~a (0)" label)
      (string-join
       (cons (format "~a (~a):" label (length nodes))
             (map (lambda (n) (format "  ~a" (format-node n))) nodes))
       "\n")))

(define (format-node-list nodes)
  (format-labeled-nodes "Nodes" nodes))

(define (format-neighbors nodes)
  (format-labeled-nodes "Neighbors" nodes))

(define (format-results nodes)
  (format-labeled-nodes "Results" nodes))

(define (format-edge-list edges)
  (if (null? edges)
      "Edges (0)"
      (string-join
       (cons (format "Edges (~a):" (length edges))
             (map (lambda (e) (format "  ~a" (format-edge e))) edges))
       "\n")))

(define (format-path nodes)
  (if (null? nodes)
      "No path found"
      (format "Path (~a hops):\n  ~a"
              (- (length nodes) 1)
              (string-join (map (lambda (n) (format "[~a]" (node-id n))) nodes) " -> "))))
