#lang racket
(require "./model.rkt")

(provide get-node get-edge dump match-nodes match-edges neighbors shortest-path)

(define (matches-props? props where)
  (define p (or props (hash))) ; props but no #f
  (for/and ([(k expected) (in-hash (or where (hash)))])
    (and (hash-has-key? p k) ; check whether props has k and value matches expected
         (equal? (hash-ref p k) expected)))) ; no JSON funniness needed!

(define (get-node db id) ; gets the node, I guess
  (hash-ref (graph-db-nodes db) id #f))

(define (get-edge db source target rel)
  (findf (lambda (e) ; finds the first edge that satisfies same target and rel
           (and (equal? (edge-target e) target)
                (equal? (edge-rel e) rel)))
         (hash-ref (graph-db-out-edges db) source '()))) ; iterating through out-edges

(define (match-nodes db source where)
  (define pool
    (if source
        source ; if a source is provided, use that, otherwise the whole db
        (hash-values (graph-db-nodes db))))
  (filter (lambda (n) ; return matching props within source
            (matches-props? (node-props n) where)) pool))

(define (match-edges db source target rel where)
  (define s (or source "")) ; safe versions in case any are false
  (define t (or target ""))
  (define r (or rel ""))
  (define pool
    (if (string=? s "") ; "" is truthy, so no if source
        (append* (hash-values (graph-db-out-edges db))) ; combine all out-edges to list
        (hash-ref (graph-db-out-edges db) s '()))) ; just the source pool
  (filter (lambda (e) ; ensure target, rel, and props check
            (and (or (string=? t "")
                     (equal? (edge-target e) t))
                 (or (string=? r "")
                     (equal? (edge-rel e) r))
                 (matches-props? (edge-props e) where)))
          pool))

(define (dump db)
  (let ([all-nodes (hash-values (graph-db-nodes db))]
        [all-edges (append* (hash-values (graph-db-out-edges db)))])
    (values all-nodes all-edges))) ; return lists of nodes and edges

(define (neighbors db source direction rel depth)
  (define (edge-neighbor-ids edges get-id rel) ; keep edges with correct rel
    (map get-id
         (filter (lambda (e) (or (string=? rel "") (equal? (edge-rel e) rel)))
                 edges)))
  (if (null? source)
      '()
      (let* ([valid-source (filter node? source)] ; drops #f entries
             [start-ids (for/list ([n (in-list valid-source)])
                          (if (hash-has-key? (graph-db-nodes db) (node-id n))
                              (node-id n)
                              (error 'neighbors "node ~a not found" (node-id n))))]
             [initial (for/hash ([id (in-list start-ids)]) (values id #t))]) ; list of starting ids
        (define-values (_final-level visited)
          (for/fold ([level (remove-duplicates start-ids)] ; level = nodes at the frontier
                     [visited initial])
                    ([_ (in-range (max 1 depth))]) ; repeat depth times
            (if (null? level)
                (values '() visited) ; if level empty
                (let* ([candidates ; loops over curr nodes, grabs in and out ids, appends to candidates
                        (for/fold ([ids '()]) ([curr (in-list level)])
                          (define out-ids
                            (if (string=? direction "in")
                                '()
                                (edge-neighbor-ids (hash-ref (graph-db-out-edges db) curr '()) edge-target rel)))
                          (define in-ids
                            (if (string=? direction "out")
                                '()
                                (edge-neighbor-ids (hash-ref (graph-db-in-edges db) curr '()) edge-source rel)))
                          (append ids out-ids in-ids))]
                       [next-level ; drops visited ids and repeats
                        (remove-duplicates
                          (filter-not (lambda (id) (hash-has-key? visited id)) candidates))]
                       [next-visited ; adds next ids into visited
                        (for/fold ([v visited]) ([id (in-list next-level)])
                          (hash-set v id #t))])
                  (values next-level next-visited))))) ; next iteration
        (map (lambda (id) (hash-ref (graph-db-nodes db) id))
             (filter-not (lambda (id) (hash-has-key? initial id)) ; remove ids in initial
                         (hash-keys visited))))))


(define (shortest-path db from to)
  (define (reconstruct-path db parent at acc) ; helper
    (if (not at) ; base case: found beginning
        acc
        (reconstruct-path db ; cons to acc and move up
                          parent
                          (hash-ref parent at)
                          (cons (hash-ref (graph-db-nodes db) at) acc))))
  (define (bfs queue parent)
    (if (null? queue) ; queue empty; not found
        '()
        (let ([curr (first queue)] ; "pop" front of queue
              [rest (rest queue)])
          (if (equal? curr to) ; reached? reconstruct path
              (reconstruct-path db parent to '())
              (let* ([out-targets (map edge-target (hash-ref (graph-db-out-edges db) curr '()))]
                     [new-targets (remove-duplicates
                                    (filter-not (lambda (t) (hash-has-key? parent t)) out-targets))]
                     [next-parent (for/fold ([p parent]) ([t (in-list new-targets)])
                                    (hash-set p t curr))]) ; record parent
                (bfs (append rest new-targets) next-parent))))))
  (cond ; from and to exist and are not equal
    [(not (hash-has-key? (graph-db-nodes db) from))
     (error 'shortest-path "'from' node ~a not found" from)]
    [(not (hash-has-key? (graph-db-nodes db) to))
     (error 'shortest-path "'to' node ~a not found" to)]
    [(equal? from to)
     (list (hash-ref (graph-db-nodes db) from))]
    [else
     (bfs (list from) (hash from #f))]))