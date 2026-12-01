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

type ASTNode struct {
	Type ASTNodeType
	Value string
	Children []*ASTNode
}