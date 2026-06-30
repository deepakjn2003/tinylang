package parser

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/src/tokens"
)

func Parse(_ []tokens.Token) {}

type parser struct {
	CurrentPosition int
	Tokens          []tokens.Token
}

func (p *parser) peek() tokens.Token {
	return p.Tokens[p.CurrentPosition]
}

func (p *parser) isAtEnd() bool {
	return p.peek().Type == tokens.EOF
}

func (p *parser) advance() tokens.Token {
	if !p.isAtEnd() {
		p.CurrentPosition += 1
	}

	return p.Tokens[p.CurrentPosition-1]
}

func (p *parser) check(tokentype tokens.TokenType) bool {
	if p.isAtEnd() {
		return p.peek().Type == tokens.EOF
	}

	return p.peek().Type == tokentype
}

func (p *parser) consume(tokenType tokens.TokenType, message string) (tokens.Token, error) {
	if p.check(tokenType) {
		return p.advance(), nil
	}

	return tokens.Token{}, fmt.Errorf("%s", message)
}

func (p *parser) match(tokenTypes ...tokens.TokenType) bool {
	for _, tokenType := range tokenTypes {
		if p.check(tokenType) {
			p.advance()
			return true
		}
	}

	return false
}
