#lang racket
(require json "./model.rkt")

(provide read-lines append-lines open props->json compact wipe)

(define (json->props str) ; jsexpr uses symbols instead of strings, so we need to convert
  (let ([j (string->jsexpr str)]) ; json -> j
    (if (hash? j) ; not null?
        (for/hash ([(k v) (in-hash j)]) ; yes: build string with hashes instead of symbols
          (values (symbol->string k) v))
        (hash)))) ; no: return empty hash

(define (props->json props)
  (jsexpr->string
    (for/hasheq ([(k v) (in-hash (or props (hash)))]) ; builds hash with symbols
      (values (if (symbol? k) k (string->symbol k)) v))))

(define (replay-nodes lines)
  (for/fold ([nodes (hash)]) ([line (in-list lines)]) ; go through lines
    (let ([trimmed (string-trim line)]) ; bind trimmed lined to `trimmed`
      (cond
        [(string-prefix? trimmed "+") ; if starts with +
         (let ([parts (string-split (substring trimmed 1) "|")]) ; split on "|"
           (if (< (length parts) 2) ; if less than two parts
               (error 'replay-nodes "invalid node record")
               (let* ([id (first parts)] ; bind id
                      [props (json->props (string-join (rest parts) "|"))]) ; binds props, keeping "|"s
                 (hash-set nodes id (node id props)))))] ; return new updated hash
        [(string-prefix? trimmed "-") ; if starts with -
         (hash-remove nodes (substring trimmed 1))] ; returns has without node
        [else nodes]))))

(define (replay-edges lines nodes)
  (for/fold ([out-edges (hash)] ; start with two empty hash maps
             [in-edges (hash)])
            ([line (in-list lines)]) ; iterate through lines
    (let ([trimmed (string-trim line)])
      (cond
        [(string-prefix? trimmed "+") ; if starts with +
         (let ([parts (string-split (substring trimmed 1) "|")])
           (if (< (length parts) 4)
               (error 'replay-edges "invalid edge record")
               (let* ([src (first parts)] ; split pieces into correct parts
                      [tgt (second parts)]
                      [rel (third parts)]
                      [json-str (string-join (drop parts 3) "|")])
                 (if (and (hash-has-key? nodes src) ; ensure both src and tgt node exist
                          (hash-has-key? nodes tgt))
                     (let* ([new-edge (edge src tgt rel (json->props json-str))] ; add new edge to both lists
                            [new-out (hash-update out-edges src
                                                  (lambda (lst)
                                                    (cons new-edge (del-edge-from-list lst src tgt rel)))
                                                  '())]
                            [new-in (hash-update in-edges tgt
                                                 (lambda (lst)
                                                   (cons new-edge (del-edge-from-list lst src tgt rel)))
                                                 '())])
                       (values new-out new-in)) ; return new lists
                     (values out-edges in-edges)))))] ; if src or target not found
        [(string-prefix? trimmed "-") ; if starts with -
         (let ([parts (string-split (substring trimmed 1) "|")])
           (if (= (length parts) 3)
               (let* ([src (first parts)]
                      [tgt (second parts)]
                      [rel (third parts)]
                      [new-out (hash-update out-edges src
                                            (lambda (lst)
                                              (del-edge-from-list lst src tgt rel))
                                            '())]
                      [new-in (hash-update in-edges tgt
                                           (lambda (lst)
                                             (del-edge-from-list lst src tgt rel))
                                           '())])
                 (values new-out new-in)) ; return new lists
               (values out-edges in-edges)))] ; not three parts
        [else (values out-edges in-edges)])))) ; blank lines change nothing

(define (read-lines path)
  (if (file-exists? path)
      (file->lines path) ; if it exists, return the stringified version
      '())) ; if not, an empty list

(define (append-lines db filename lines)
  (if (null? lines)
      (void) ; if nothing was passed in
      (let ([full-path (build-path (graph-db-path db) filename)]) ; build path to file
        (call-with-output-file full-path ; write lines to file
          (lambda (out)
            (for ([line (in-list lines)])
              (displayln line out)))
          #:exists 'append))))

(define (open path)
  (make-directory* path) ; ensures folder exists
  (define node-lines (read-lines (build-path path "nodes.wal"))) ; gets nodes
  (define nodes (replay-nodes node-lines)) ; binds to node data structure
  (define edge-lines (read-lines (build-path path "edges.wal")))
  (define-values (out-edges in-edges) (replay-edges edge-lines nodes)) ; binds both in and out at once
  (graph-db path nodes out-edges in-edges)) ; return created graph

(define (compact db)
  (define dir (graph-db-path db))
  (make-directory* dir)
  (define nodes-tmp (build-path dir "nodes.wal.tmp")) ; create temp files
  (define edges-tmp (build-path dir "edges.wal.tmp"))
  (with-handlers ([exn:fail? (lambda (e)
                               (when (file-exists? nodes-tmp) (delete-file nodes-tmp))
                               (when (file-exists? edges-tmp) (delete-file edges-tmp))
                               (raise e))])
    (call-with-output-file nodes-tmp
      (lambda (out) ; write node lines from memory
        (for ([n (in-hash-values (graph-db-nodes db))])
          (displayln (format "+~a|~a" (node-id n) (props->json (node-props n))) out)))
      #:exists 'truncate/replace) ; truncate or delete file before writing
    (call-with-output-file edges-tmp
      (lambda (out)
        (for ([edge-list (in-hash-values (graph-db-out-edges db))])
          (for ([e (in-list edge-list)]) ; write edge lines from memory
            (displayln (format "+~a|~a|~a|~a"
                               (edge-source e)
                               (edge-target e)
                               (edge-rel e)
                               (props->json (edge-props e)))
                       out))))
      #:exists 'truncate/replace)
    (rename-file-or-directory nodes-tmp (build-path dir "nodes.wal") #t) ; un-temp files, overwriting old ones okay
    (rename-file-or-directory edges-tmp (build-path dir "edges.wal") #t)))

(define (wipe db)
  (define dir (graph-db-path db))
  (close-output-port ; truncate files and immediately close the output port
    (open-output-file (build-path dir "nodes.wal")
                      #:exists 'truncate/replace))
  (close-output-port
    (open-output-file (build-path dir "edges.wal")
                      #:exists 'truncate/replace))
  (new-graph dir))