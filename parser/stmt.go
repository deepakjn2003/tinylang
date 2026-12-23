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

type AssignStmt struct {
	Name  string
	Value Expr
}

func (AssignStmt) isStmt() {}
func (a AssignStmt) String() string {
	return fmt.Sprintf("%s = %s;", a.Name, a.Value)
}