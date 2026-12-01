#lang racket

(provide (struct-out token) display-tokens)

; token: is a symbol value is a string
(struct token (type value) #:transparent)

; Display tokens
(define (display-tokens l)
  (for ([tkn l])
    (display (format "Tkn (~a ~s)\n" (token-type tkn) (token-value tkn)))))
