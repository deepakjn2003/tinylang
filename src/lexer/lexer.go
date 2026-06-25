package lexer

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/src/tokens"
)

type Lexer struct {
	currentPosition int
	input           string
	tokens          []tokens.Token
}

func ScanTokens(input string) ([]tokens.Token, error) {

	l := &Lexer{
		currentPosition: 0,
		input:           input,
		tokens:          make([]tokens.Token, 0),
	}

	for !l.isAtEnd() {
		token, err := l.scanNextToken()

		if err != nil {
			return nil, err
		}

		if token.Type != tokens.BLANK {
			l.tokens = append(l.tokens, token)
		}
	}

	return l.tokens, nil
}

func (l *Lexer) isAtEnd() bool {
	return l.currentPosition >= len(l.input)
}

// reads byte by byte
func (l *Lexer) advance() byte {
	ch := l.input[l.currentPosition]
	for isBlank(ch) {
		l.currentPosition++
	}
	return ch
}

func (l *Lexer) peek(pos int) byte {
	if pos >= len(l.input) {
		return ' '
	}
	return l.input[pos]
}

func (l *Lexer) scanNumber(pos int) string {
	start := pos

	// read until encountring an non digit character
	for isDigit(l.peek(pos)) {
		pos++
	}

	// move the currentpostion of the lexer
	l.currentPosition = pos

	return l.input[start:pos]
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isBlank(ch byte) bool {
	return ch == ' ' || ch == '\n' || ch == '\r' || ch == '\t'
}

func (l *Lexer) scanNextToken() (tokens.Token, error) {
	char := l.advance()

	if isDigit(char) {
		return tokens.Token{
			Type:    tokens.NUMBER,
			Literal: l.scanNumber(l.currentPosition - 1),
		}, nil
	}

	switch char {
	case '+':
		return getToken(tokens.PLUS, char), nil
	case '-':
		return getToken(tokens.MINUS, char), nil
	case '*':
		return getToken(tokens.STAR, char), nil
	case '/':
		return getToken(tokens.SLASH, char), nil
	case '(':
		return getToken(tokens.OPEN_PAREN, char), nil
	case ')':
		return getToken(tokens.CLOSE_PAREN, char), nil
	case ' ', '\n', '\r', '\t':
		// white spaces; must return BLANK token that must me skipped
		return tokens.Token{
			Type: tokens.BLANK,
		}, nil

	}
	return tokens.Token{}, fmt.Errorf("Unecpected charater: '%b' at postion: %d ", char, l.currentPosition)

}

func getToken(typ tokens.TokenType, lit byte) tokens.Token {
	return tokens.Token{
		Type:    typ,
		Literal: string(lit),
	}
}
