#lang racket
(require "./model.rkt")

(provide add-node add-edge upd-node upd-edge)

(define (add-node db id props)
  (if (hash-has-key? (graph-db-nodes db) id) ; db has id?
      (error "node already exists") ; yes: error
      (let* ([new-node (node id props)] ; no:
             [new-nodes (hash-set (graph-db-nodes db) id new-node)]) ; makes new id:struct hash with new node
        (struct-copy graph-db db [nodes new-nodes])))) ; copies and returns db with nodes replaced

(define (add-edge db source target rel props)
  (cond
    [(not (hash-has-key? (graph-db-nodes db) source))
     (error "source node not found")]
    [(not (hash-has-key? (graph-db-nodes db) target))
     (error "target node not found")]
    [(ormap (lambda (e) ; applies "are the target and rel equal?" until #t to:
              (and (equal? (edge-target e) target)
                   (equal? (edge-rel e) rel)))
            (hash-ref (graph-db-out-edges db) source '())) ; this: list of outgoing from source
     (error "edge already exists")] ; if #t, error
    [else ; we're good
     (let* ([new-edge (edge source target rel props)] ; replacement edge struct
            [new-in-edges (hash-update (graph-db-in-edges db) ; new hash table with
                                       target ; updated target
                                       (lambda (lst) (cons new-edge lst)) ; that has had new-edge `cons`ed to it
                                       '())]
            [new-out-edges (hash-update (graph-db-out-edges db)
                                        source
                                        (lambda (lst) (cons new-edge lst))
                                        '())])
       (struct-copy graph-db db ; creates new, updated db
                    [out-edges new-out-edges] ; replacing old with new
                    [in-edges new-in-edges]))]))

(define (upd-node db id props del-keys)
  (if (not (hash-has-key? (graph-db-nodes db) id)) ; does id exist? if not,
      (error "node not found") ; else:
      (let* ([old-node (hash-ref (graph-db-nodes db) id)]
             [old-props (node-props old-node)]
             [props-after-del (for/fold ([h old-props]) ; go through old props
             ([k del-keys])
             (hash-remove h k))] ; remove key k at each step
        [final-props (for/fold ([h props-after-del])
                               ([(k v) (in-hash props)])
                       (hash-set h k v))] ; set new props
        [updated-node (struct-copy node old-node [props final-props])]
        [new-nodes (hash-set (graph-db-nodes db) id updated-node)]) ; create new nodes
        (struct-copy graph-db db [nodes new-nodes])))) ; overwrite old nodes

(define (upd-edge db source target rel props del-keys)
  (let ([old-edge (findf (lambda (e) ; function to find matching edge, saving to old-edge
          (and (equal? (edge-target e) target)
               (equal? (edge-rel e) rel)))
          (hash-ref (graph-db-out-edges db) source '()))])
    (if (not old-edge)
        (error "edge not found") ; else:
        (let* ([old-props (edge-props old-edge)] ; take out props from old-edge
               [props-after-del (for/fold ([h old-props]) ; remove all del-keys from props
                                         ([k del-keys])
                                 (hash-remove h k))]
          [final-props (for/fold ([h props-after-del]) ; overwrite with new props
                                 ([(k v) (in-hash props)])
                         (hash-set h k v))]
          [updated-edge (struct-copy edge old-edge [props final-props])]
          [new-out-edges (hash-update (graph-db-out-edges db) ; replace all
                            source ; edges
                            (lambda (lst)
                              (map (lambda (e) ; with their correct updated edges
                                     (if (and (equal? (edge-target e) target)
                                              (equal? (edge-rel e) rel))
                                         updated-edge
                                         e))
                                   lst))
                            '())]
          [new-in-edges (hash-update (graph-db-in-edges db)
                           target ; same with target
                           (lambda (lst)
                             (map (lambda (e)
                                    (if (and (equal? (edge-source e) source)
                                             (equal? (edge-rel e) rel))
                                        updated-edge
                                        e))
                                  lst))
                           '())])
                        (struct-copy graph-db db ; return new db
             [out-edges new-out-edges]
             [in-edges  new-in-edges])))))