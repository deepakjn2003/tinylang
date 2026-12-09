package parser

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/src/tokens"
)

type Expr interface {
	isExpr()
	String() string
}

// Number Literal that only contians number
type NumberLiteral struct {
	Value int
}

func (NumberLiteral) isExpr() {}
func (n NumberLiteral) String() string {
	return fmt.Sprintf("%d", n.Value)
}

// Binary epression [ E 'OP' E]
type Binary struct {
	Left     Expr
	Operator tokens.Token
	Right    Expr
}

func (Binary) isExpr() {}
func (b Binary) String() string {
	return fmt.Sprintf("(%s %s %s)", b.Operator.Literal, b.Left, b.Right)
}

// Unary expression [ 'OP' E ]
type Unary struct {
	Operator tokens.Token
	Operand  Expr
}

func (Unary) isExpr() {}
func (u Unary) String() string {
	return fmt.Sprintf("(%s %s)", u.Operator.Literal, u.Operand)
}

// variable
type Variable struct {
	Name string
}

func (Variable) isExpr() {}
func (v Variable) String() string {
	return v.Name
}
