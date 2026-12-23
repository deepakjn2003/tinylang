package parser

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/deepakjn2003/tinylang/tokens"
)

/*
Grammar:

program     -> statement* EOF
statement   -> "let" IDENTIFIER "=" expression ";" | IDENTIFIER "=" expression ";" | expression ";"
expression  -> term ( ( "+" | "-" ) term )*
term        -> factor ( ( "*" | "/" ) factor )*
factor      -> "-" factor | NUMBER | IDENTIFIER | "(" expression ")"
*/

type parser struct {
	currentPosition int
	tokens          []tokens.Token
}

func NewParser(tokens []tokens.Token) *parser {
	return &parser{
		currentPosition: 0,
		tokens:          tokens,
	}
}

func (p *parser) peek() tokens.Token {
	if p.currentPosition >= len(p.tokens) {
		return tokens.Token{Type: tokens.EOF}
	}

	return p.tokens[p.currentPosition]
}

func (p *parser) peekNext() tokens.Token {
	if p.currentPosition+1 >= len(p.tokens) {
		return tokens.Token{Type: tokens.EOF}
	}

	return p.tokens[p.currentPosition+1]
}

func (p *parser) isAtEnd() bool {
	return p.peek().Type == tokens.EOF
}

func (p *parser) advance() tokens.Token {
	current := p.peek()

	if !p.isAtEnd() {
		p.currentPosition++
	}

	return current
}

func (p *parser) check(tokenType tokens.TokenType) bool {
	if p.isAtEnd() {
		return tokenType == tokens.EOF
	}

	return p.peek().Type == tokenType
}

func (p *parser) consume(tokenType tokens.TokenType, message string) (tokens.Token, error) {
	if p.check(tokenType) {
		return p.advance(), nil
	}

	return tokens.Token{}, errorAt(p.peek(), "%s (found %s)", message, p.peek().Type)
}

func (p *parser) match(tokenTypes ...tokens.TokenType) bool {
	if slices.ContainsFunc(tokenTypes, p.check) {
		p.advance()
		return true
	}

	return false
}

func (p *parser) prev() tokens.Token {
	return p.tokens[p.currentPosition-1]
}

func errorAt(token tokens.Token, format string, args ...any) error {
	return fmt.Errorf("line %d:%d: %s", token.Line, token.Column, fmt.Sprintf(format, args...))
}

func (p *parser) Parse() ([]Statement, error) {
	statements := make([]Statement, 0)

	for !p.isAtEnd() {
		statement, err := p.parseStatement()
		if err != nil {
			return nil, err
		}

		statements = append(statements, statement)
	}

	return statements, nil
}

func (p *parser) parseStatement() (Statement, error) {
	if p.match(tokens.LET) {
		return p.parseVarDeclaration()
	}
	if p.check(tokens.IDENTIFIER) && p.peekNext().Type == tokens.EQUAL {
		return p.parseAssignment()
	}

	return p.parseExpressionStatement()
}

func (p *parser) parseVarDeclaration() (Statement, error) {
	name, err := p.consume(tokens.IDENTIFIER, "expected variable name after 'let'")
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.EQUAL, "expected '=' after variable name"); err != nil {
		return nil, err
	}

	initializer, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.SEMICOLON, "expected ';' after variable declaration"); err != nil {
		return nil, err
	}

	return VarDeclaration{
		Name:        name.Literal,
		Initializer: initializer,
	}, nil
}

func (p *parser) parseExpressionStatement() (Statement, error) {
	expression, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.SEMICOLON, "expected ';' after expression"); err != nil {
		return nil, err
	}

	return ExpressionStmt{
		Expression: expression,
	}, nil
}

func (p *parser) parseExpression() (Expr, error) {
	workingExpression, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	for p.match(tokens.PLUS, tokens.MINUS) {
		operator := p.prev()
		parsedTerm, err := p.parseTerm()
		if err != nil {
			return nil, err
		}

		workingExpression = Binary{
			Left:     workingExpression,
			Operator: operator,
			Right:    parsedTerm,
		}
	}

	return workingExpression, nil
}

func (p *parser) parseTerm() (Expr, error) {
	workingExpression, err := p.parseFactor()
	if err != nil {
		return nil, err
	}

	for p.match(tokens.SLASH, tokens.STAR) {
		operator := p.prev()
		parsedFactor, err := p.parseFactor()
		if err != nil {
			return nil, err
		}

		workingExpression = Binary{
			Left:     workingExpression,
			Operator: operator,
			Right:    parsedFactor,
		}
	}

	return workingExpression, nil
}

func (p *parser) parseFactor() (Expr, error) {
	if p.match(tokens.MINUS) {
		operator := p.prev()

		operand, err := p.parseFactor()
		if err != nil {
			return nil, err
		}

		return Unary{
			Operator: operator,
			Operand:  operand,
		}, nil
	}

	if p.match(tokens.NUMBER) {
		literal := p.prev()
		val, err := strconv.Atoi(literal.Literal)
		if err != nil {
			return nil, errorAt(literal, "invalid number %q: %v", literal.Literal, err)
		}

		return NumberLiteral{
			Value: val,
		}, nil
	}

	if p.match(tokens.IDENTIFIER) {
		return Variable{
			Name: p.prev().Literal,
		}, nil
	}

	if p.match(tokens.OPEN_PAREN) {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		if _, err := p.consume(tokens.CLOSE_PAREN, "expected ')'"); err != nil {
			return nil, err
		}

		return expr, nil
	}

	return nil, errorAt(
		p.peek(),
		"expected expression, found %s",
		p.peek().Type,
	)
}

func (p *parser) parseAssignment() (Statement, error) {
	name, err := p.consume(tokens.IDENTIFIER, "expected variable in the assignment")
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.EQUAL, "expected an '=' after the variable"); err != nil {
		return nil, err
	}

	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.SEMICOLON, "expected ';' after assignment"); err != nil {
		return nil, err
	}

	return AssignStmt{
		Name: name.Literal,
		Value: value,
	}, nil

}
