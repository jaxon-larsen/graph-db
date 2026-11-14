package parser

type TokenType int

const (
	TokenSymbol TokenType = iota
	TokenKeyword
	TokenString
	TokenNumber
	TokenBoolean
	TokenLParen
	TokenRParen
)

type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}
