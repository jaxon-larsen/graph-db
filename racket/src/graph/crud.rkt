#lang racket
(require "./model.rkt" "./storage.rkt")

(provide add-node
         add-edge
         upd-node
         upd-edge
         del-node
         del-edge)

; helper functions

(define (validate-identifier name val) ; check for bad strings
  (cond
    [(not (string? val))
     (error 'validate-identifier "~a must be a string" name)]
    [(string=? (string-trim val) "")
     (error 'validate-identifier "~a must not be empty" name)]
    [(or (string-contains? val "|")
         (string-contains? val "\n")
         (string-contains? val "\r"))
     (error 'validate-identifier "~a contains a forbidden character" name)]))

(define (update-props old-props props del-keys) ; duplicated logic across update functions
  (let ([props-after-del (for/fold ([h (or old-props (hash))]) ; remove all del-keys from props
                                   ([k (or del-keys '())])
                           (hash-remove h k))])
    (for/fold ([h props-after-del]) ; overwrite with new props
              ([(k v) (in-hash (or props (hash)))])
      (hash-set h k v))))

(define (add-node db id props)
  (validate-identifier "node id" id)
  (if (hash-has-key? (graph-db-nodes db) id) ; db has id?
      (error 'add-node "node ~a already exists" id) ; yes: error
      (let* ([p (or props (hash))] ; protection in case props are #f
             [new-node (node id p)] ; no:
             [new-nodes (hash-set (graph-db-nodes db) id new-node)]) ; makes new id:struct hash with new node
        (append-lines db "nodes.wal" (list (format "+~a|~a" id (props->json p))))
        (struct-copy graph-db db [nodes new-nodes])))) ; copies and returns db with nodes replaced

(define (add-edge db source target rel props)
  (validate-identifier "source edge" source)
  (validate-identifier "target edge" target)
  (validate-identifier "edge relationships" rel)
  (cond
    [(not (hash-has-key? (graph-db-nodes db) source))
     (error 'add-edge "source node ~a not found" source)]
    [(not (hash-has-key? (graph-db-nodes db) target))
     (error 'add-edge "target node ~a not found" target)]
    [(ormap (lambda (e) ; applies "are the target and rel equal?" until #t to:
              (and (equal? (edge-target e) target)
                   (equal? (edge-rel e) rel)))
            (hash-ref (graph-db-out-edges db) source '())) ; this: list of outgoing from source
     (error 'add-edge "edge ~a -> ~a (~a) already exists" source target rel)] ; if #t, error
    [else ; we're good
     (let* ([p (or props (hash))]
            [new-edge (edge source target rel p)] ; replacement edge struct
            [new-in-edges (hash-update (graph-db-in-edges db) ; new hash table with
                                       target ; updated target
                                       (lambda (lst) (cons new-edge lst)) ; that has had new-edge `cons`ed to it
                                       '())]
            [new-out-edges (hash-update (graph-db-out-edges db)
                                        source
                                        (lambda (lst) (cons new-edge lst))
                                        '())])
       (append-lines db "edges.wal" (list (format "+~a|~a|~a|~a" source target rel (props->json p))))
       (struct-copy graph-db db ; creates new, updated db
         [out-edges new-out-edges] ; replacing old with new
         [in-edges new-in-edges]))]))

(define (upd-node db id props del-keys)
  (if (not (hash-has-key? (graph-db-nodes db) id)) ; does id exist? if not,
      (error 'upd-node "node ~a not found" id) ; else:
      (let* ([old-node (hash-ref (graph-db-nodes db) id)]
             [final-props (update-props (node-props old-node) props del-keys)]
             [updated-node (struct-copy node old-node [props final-props])]
             [new-nodes (hash-set (graph-db-nodes db) id updated-node)]) ; create new nodes
        (append-lines db "nodes.wal" (list (format "+~a|~a" id (props->json final-props))))
        (struct-copy graph-db db [nodes new-nodes])))) ; overwrite old nodes


(define (upd-edge db source target rel props del-keys)
  (let ([old-edge (findf (lambda (e) ; function to find matching edge, saving to old-edge
                           (and (equal? (edge-target e) target)
                                (equal? (edge-rel e) rel)))
                         (hash-ref (graph-db-out-edges db) source '()))])
    (if (not old-edge)
        (error 'upd-edge "edge ~a -> ~a (~a) not found" source target rel) ; else:
        (let* ([final-props (update-props (edge-props old-edge) props del-keys)]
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
          (append-lines db "edges.wal" (list (format "+~a|~a|~a|~a" source target rel (props->json final-props))))
          (struct-copy graph-db db ; return new db
            [out-edges new-out-edges]
            [in-edges new-in-edges])))))

(define (del-node db id)
  (if (not (hash-has-key? (graph-db-nodes db) id))
      (error 'del-node "node ~a not found" id) ; else:
      (let* ([cleaned-in-edges ; remove id's outgoing edges from the incoming edges of other nodes
              (for/fold ([in-edges (graph-db-in-edges db)]) ; for edge in in-edges
                        ([e (in-list (hash-ref (graph-db-out-edges db) id '()))])
                (if (equal? (edge-target e) id) ; if it's connected to id
                    in-edges
                    (hash-update in-edges ; remove the edge from the list
                                 (edge-target e)
                                 (lambda (lst)
                                   (del-edge-from-list lst (edge-source e) (edge-target e) (edge-rel e)))
                                 '())))]
             [cleaned-out-edges ; remove id's incoming edges from the outgoing edges of other nodes
              (for/fold ([out-edges (graph-db-out-edges db)])
                        ([e (in-list (hash-ref (graph-db-in-edges db) id '()))])
                (if (equal? (edge-source e) id)
                    out-edges
                    (hash-update out-edges
                                 (edge-source e)
                                 (lambda (lst)
                                   (del-edge-from-list lst (edge-source e) (edge-target e) (edge-rel e)))
                                 '())))]
             [new-nodes (hash-remove (graph-db-nodes db) id)]
             [new-out-edges (hash-remove cleaned-out-edges id)]
             [new-in-edges (hash-remove cleaned-in-edges id)]
             [out-tombstones ; generate lists of tombstones
              (for/list ([e (in-list (hash-ref (graph-db-out-edges db) id '()))]) ; binds e to edges connected to id
                (format "-~a|~a|~a" (edge-source e) (edge-target e) (edge-rel e)))] ; write tombstone
             [in-tombstones
              (for/list ([e (in-list (hash-ref (graph-db-in-edges db) id '()))]
                         #:unless (equal? (edge-source e) id)) ; ensures no duplicate tombstones
                (format "-~a|~a|~a" (edge-source e) (edge-target e) (edge-rel e)))])
        (append-lines db "edges.wal" (append out-tombstones in-tombstones))
        (append-lines db "nodes.wal" (list (format "-~a" id)))
        (struct-copy graph-db db ; new graph with removed node and edges
          [nodes new-nodes]
          [out-edges new-out-edges]
          [in-edges new-in-edges]))))

(define (del-edge db source target rel)
  (if (ormap (lambda (e) ; applies " are the target and rel equal? " until #t to:
               (and (equal? (edge-target e) target)
                    (equal? (edge-rel e) rel)))
             (hash-ref (graph-db-out-edges db) source '())) ; this: list of outgoing from source
      (let* ([new-in-edges (hash-update (graph-db-in-edges db) ; new hash table with
                                        target ; updated target
                                        (lambda (lst) (del-edge-from-list lst source target rel)) ; that has the correct edge deleted
                                        '())]
             [new-out-edges (hash-update (graph-db-out-edges db)
                                         source
                                         (lambda (lst) (del-edge-from-list lst source target rel))
                                         '())])
        (append-lines db "edges.wal" (list (format "-~a|~a|~a" source target rel)))
        (struct-copy graph-db db ; creates new, updated db
          [out-edges new-out-edges] ; replacing old with new
          [in-edges new-in-edges]))
      (error 'del-edge "edge ~a -> ~a (~a) not found" source target rel))) ; if target edge not found, error