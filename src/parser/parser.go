package parser

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/deepakjn2003/tinylang/src/tokens"
)

type parser struct {
	CurrentPosition int
	Tokens          []tokens.Token
}

func NewParser(tokens []tokens.Token) *parser {
	return &parser{
		CurrentPosition: 0,
		Tokens:          tokens,
	}
}

func (p *parser) peek() tokens.Token {
	return p.Tokens[p.CurrentPosition]
}

func (p *parser) isAtEnd() bool {
	return p.peek().Type == tokens.EOF
}

func (p *parser) advance() tokens.Token {
	current := p.peek()

	if !p.isAtEnd() {
		p.CurrentPosition++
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

	return tokens.Token{}, fmt.Errorf("Failed to parse: %s", message)
}

func (p *parser) match(tokenTypes ...tokens.TokenType) bool {
	if slices.ContainsFunc(tokenTypes, p.check) {
		p.advance()
		return true
	}

	return false
}

func (p *parser) prev() tokens.Token {
	return p.Tokens[p.CurrentPosition-1]
}

func (p *parser) Parse() (Expr, error) {

	expression, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if _, err := p.consume(tokens.EOF, "expected EOF to terminate the"); err != nil {
		return nil, err
	}

	return expression, nil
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
	if p.match(tokens.NUMBER) {
		val, err := strconv.Atoi(p.prev().Literal)
		if err != nil {
			return nil, fmt.Errorf("failed to parse number %q", p.prev().Literal)
		}

		return NumberLiteral{
			Value: val,
		}, nil
	}

	if p.match(tokens.OPEN_PAREN) {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		_, err = p.consume(tokens.CLOSE_PAREN, "expected ')'")
		if err != nil {
			return nil, err
		}

		return expr, nil
	}

	return nil, fmt.Errorf(
		"expected expression, found %s",
		p.peek().Type,
	)
}
