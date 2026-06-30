package parser

import "github.com/deepakjn2003/tinylang/src/tokens"

type Expr interface {
	isExpr()
}

// Number Literal that only contians number
type NumberLiteral struct {
	Value int
}

func (NumberLiteral) isExpr() {}

// Binary epression [ E 'OP' E]
type Binary struct {
	Left      Expr
	Opertater tokens.Token
	Right     Expr
}

func (Binary) isExpr() {}
