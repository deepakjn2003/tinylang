package parser

type Statement interface {
	isStmt()
}

type VarDeclaration struct {
	Name        string
	Initializer Expr
}

func (VarDeclaration) isStmt() {}

type ExpressionStmt struct {
	Expression Expr
}

func (ExpressionStmt) isStmt() {}
