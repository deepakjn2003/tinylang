/*
Context-free grammar

*	E -> E + T
*	E -> E - T
*	E -> T

*	T -> T * F
*	T -> T / F
*	T -> F

*	T -> integer
*	T -> (E) another expression
*/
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
	BLANK
	IDENTIFIER
	LET
	EQUAL
	SIMICOLON
)

type Token struct {
	Type    TokenType
	Literal string
}

func (t Token) String() string {
	return fmt.Sprintf("Type: %s, Literal: %s", t.Type, t.Literal)
}
