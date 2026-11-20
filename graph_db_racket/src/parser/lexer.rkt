#lang racket

(require "./token.rkt")

; Export tokenize function
(provide tokenize)

; Helper for simplifying call to get-tokens
(define (tokenize str)
  (reverse (get-tokens str 0 empty)))

; str is text input
; idx is the current index
; tokens is the accumulation of generated tokens
(define (get-tokens str idx tokens)
  ; Consume whitespace and get the start of the token
  (let ([token-start (consume-whitespace str idx)])
    ; If hit the end of str return tokens else match on the current char
    (if (>= token-start (string-length str))
        tokens
        (match (string-ref str token-start)
          ; Consume the next token
          [#\( (get-tokens str (+ token-start 1) (cons (token 'lparen (substring str token-start (+ token-start 1))) tokens))]
          [#\) (get-tokens str (+ token-start 1) (cons (token 'rparen (substring str token-start (+ token-start 1))) tokens))]
          [#\" (let ([token-end (consume-string str (+ token-start 1))])
                 (get-tokens str token-end (cons (token 'string (escape-string (substring str (+ token-start 1) (- token-end 1)))) tokens)))]
          [#\: (let ([token-end (consume-keyword str (+ token-start 1))])
                 (get-tokens str token-end (cons (token 'keyword (substring str token-start token-end)) tokens)))]
          [(or #\- (? char-numeric?)) (let ([token-end (consume-number str (+ token-start 1))])
                                        (get-tokens str token-end (cons (token 'number (substring str token-start token-end)) tokens)))]
          [(? is-symbol-char?) (let* ([token-end (consume-symbol str (+ token-start 1))]
                                      [sym (substring str token-start token-end)])
                                 (match sym
                                   ["true" (get-tokens str token-end (cons (token 'boolean sym) tokens))]
                                   ["false" (get-tokens str token-end (cons (token 'boolean sym) tokens))]
                                   [else (get-tokens str token-end (cons (token 'sym sym) tokens))]))]
          [else (error "Error invalid token")]))))

; Recursively move idx forward until non whitespace
(define (consume-whitespace str idx)
  (if (and (< idx (string-length str))
           (char-whitespace? (string-ref str idx)))
      (consume-whitespace str (+ idx 1))
      idx))

; Recursively move idx forward until closing " or start of escape sequence
; Error if end of str with no closing "
(define (consume-string str idx)
  (cond
    [(>= idx (string-length str)) (error "Error End of file in TokenString expected '\"'")]
    [(char=? #\\ (string-ref str idx)) (consume-escape str (+ idx 1))]
    [(char=? #\" (string-ref str idx)) (+ idx 1)]
    [else (consume-string str (+ idx 1))]))

; Check idx for valid escape and continue string
; Error if invalid escape sequence or end of str
(define (consume-escape str idx)
  (cond
    [(>= idx (string-length str)) (error "ERROR End of file when expecting next character in escape sequence")]
    [(char=? #\n (string-ref str idx)) (consume-string str (+ idx 1))]
    [(char=? #\r (string-ref str idx)) (consume-string str (+ idx 1))]
    [(char=? #\t (string-ref str idx)) (consume-string str (+ idx 1))]
    [(char=? #\" (string-ref str idx)) (consume-string str (+ idx 1))]
    [(char=? #\\ (string-ref str idx)) (consume-string str (+ idx 1))]
    [else (error "Error Invalid escape sequence")]))

; Convert char list to string
(define (escape-string str)
  (list->string (escape-string-chars str 0)))

; Convert chars to escapes
(define (escape-string-chars str idx)
  (cond
    [(>= idx (string-length str)) empty]
    [(char=? #\\ (string-ref str idx)) (if (< (+ idx 1) (string-length str))
                                           (cons (match (string-ref str (+ idx 1))
                                                   [#\n #\newline]
                                                   [#\r #\return]
                                                   [#\t #\tab]
                                                   [#\" #\"]
                                                   [#\\ #\\]
                                                   [else (error "Error Invalid escape sequence")])
                                                 (escape-string-chars str (+ idx 2)))
                                           (error "ERROR End of file when expecting next character in escape sequence"))]
    [else (cons (string-ref str idx) (escape-string-chars str (+ idx 1)))]))

; True if a valid escape sequence
(define (is-valid-escape? c)
  (match c
    [#\n #t]
    [#\r #t]
    [#\t #t]
    [#\" #t]
    [#\\ #t]
    [else #f]))


; Recursively move idx forward until non keyword character
(define (consume-keyword str idx)
  (if (and (< idx (string-length str))
           (is-keyword-char? (string-ref str idx)))
      (consume-keyword str (+ idx 1))
      idx))

; #t if char is alphanumeric or _
(define (is-keyword-char? c)
  (or (char-alphabetic? c)
      (char-numeric? c)
      (char=? #\_ c)))

; Recursively move idx forward until not number character
(define (consume-number str idx)
  (let* ([next-pos (if (char=? #\- (string-ref str idx)) ; If there is a - consume it
                       (consume-digit str (+ idx 1))
                       (consume-digit str idx))]
         [next-pos (if (and (< next-pos (string-length str)) ; If there is a . consume it and its digits
                            (char=? #\. (string-ref str next-pos)))
                       (consume-digit str (+ next-pos 1))
                       next-pos)])
    next-pos))

; Recursively move idx forward consuming at least 1 digit
(define (consume-digit str idx)
  (cond
    [(>= idx (string-length str)) (error "Error invalid TokenNumber literal")]
    [(char-numeric? (string-ref str idx)) (consume-next-digit str (+ idx 1))]
    [else (error "Error invalid TokenNumber literal")]))

  
; Recursively move idx forward consuming 0 or more digits
(define (consume-next-digit str idx)
  (if (and (< idx (string-length str))
           (char-numeric? (string-ref str idx)))
      (consume-next-digit str (+ idx 1))
      idx))

; Recursively move idx forward until not symbol char
(define (consume-symbol str idx)
  (if (and (< idx (string-length str))
           (is-symbol-char? (string-ref str idx)))
      (consume-symbol str (+ idx 1))
      idx))

; #t if char is alphabetic or _
(define (is-symbol-char? c)
  (or (char-alphabetic? c)
      (char=? #\_ c)))