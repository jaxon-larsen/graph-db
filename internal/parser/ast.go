package parser


type ASTNodeType int

const (
	NodeList ASTNodeType = iota
	NodeSymbol
	NodeKeyword
	NodeString
	NodeNumber
	NodeBoolean
)

type Node struct {
	Type ASTNodeType
	Value string
	Children []*Node
}