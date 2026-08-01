package parser

// Node is any AST node produced by the parser.
type Node interface {
	nodeMarker()
}

// NumberNode is a numeric literal.
type NumberNode struct {
	Value float64
}

// UnaryMinusNode negates its operand (binds looser than ^).
type UnaryMinusNode struct {
	Operand Node
}

// PercentNode is a % marker. Its evaluation depends on context:
// as the right child of +/- it is relative (% of the left operand);
// everywhere else (standalone, *, /, ^) it is a pure fraction (operand/100).
type PercentNode struct {
	Operand Node
}

// BinaryNode is a binary operator node: + - * / ^.
type BinaryNode struct {
	Op    string
	Left  Node
	Right Node
}

// FuncNode applies a named function (sqrt, log, ln, sen, cos, tg) to its argument.
// The Name field carries the raw identifier text from the source.
type FuncNode struct {
	Name string
	Arg  Node
}

func (*NumberNode) nodeMarker()      {}
func (*UnaryMinusNode) nodeMarker()  {}
func (*PercentNode) nodeMarker()      {}
func (*BinaryNode) nodeMarker()       {}
func (*FuncNode) nodeMarker()         {}
