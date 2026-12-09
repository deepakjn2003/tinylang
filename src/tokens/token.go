package tokens

import "fmt"

//go:generate stringer -type=TokenType
type TokenType int

const (
	NUMBER TokenType = iota
	PLUS
	MINUS
	STAR
	SLASH
	OPEN_PAREN
	CLOSE_PAREN
	EOF
	IDENTIFIER
	LET
	EQUAL
	SEMICOLON
)

// Token is a single lexical unit. Line and Column are 1-based and point at
// the first character of the token.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("%d:%d %s %q", t.Line, t.Column, t.Type, t.Literal)
}
