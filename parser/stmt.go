package parser

import "fmt"

type Statement interface {
	isStmt()
	String() string
}

type VarDeclaration struct {
	Name        string
	Initializer Expr
}

func (VarDeclaration) isStmt() {}
func (v VarDeclaration) String() string {
	return fmt.Sprintf("let %s = %s;", v.Name, v.Initializer)
}

type ExpressionStmt struct {
	Expression Expr
}

func (ExpressionStmt) isStmt() {}
func (e ExpressionStmt) String() string {
	return fmt.Sprintf("%s;", e.Expression)
}
