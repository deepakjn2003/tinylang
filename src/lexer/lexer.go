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

	l.tokens = append(l.tokens, tokens.Token{Type: tokens.EOF})
	return l.tokens, nil
}

func (l *Lexer) isAtEnd() bool {
	return l.currentPosition >= len(l.input)
}

// reads byte by byte
func (l *Lexer) advance() byte {
	if l.isAtEnd() {
		return 0
	}

	ch := l.input[l.currentPosition]
	l.currentPosition++
	return ch
}

func (l *Lexer) peek(pos int) byte {
	if pos < 0 || pos >= len(l.input) {
		return ' '
	}
	return l.input[pos]
}

func (l *Lexer) scanNumber(start int) string {
	pos := start

	for isDigit(l.peek(pos)) {
		pos++
	}

	l.currentPosition = pos
	if start < 0 || start > len(l.input) {
		return ""
	}
	if pos > len(l.input) {
		pos = len(l.input)
	}

	return l.input[start:pos]
}

func (l *Lexer) scanIndentifier(start int) string {
	pos := start

	for isLetter(l.peek(pos)) {
		pos++
	}

	l.currentPosition = pos
	if start < 0 || start > len(l.input) {
		return ""
	}
	if pos > len(l.input) {
		pos = len(l.input)
	}

	return l.input[start:pos]
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isBlank(ch byte) bool {
	return ch == ' ' || ch == '\n' || ch == '\r' || ch == '\t'
}

func isLetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func (l *Lexer) scanNextToken() (tokens.Token, error) {
	for !l.isAtEnd() && isBlank(l.peek(l.currentPosition)) {
		l.currentPosition++
	}

	if l.isAtEnd() {
		return tokens.Token{Type: tokens.EOF}, nil
	}

	char := l.advance()

	if isDigit(char) {
		start := l.currentPosition - 1
		return tokens.Token{
			Type:    tokens.NUMBER,
			Literal: l.scanNumber(start),
		}, nil
	}

	if isLetter(char) {
		start := l.currentPosition - 1
		literal := l.scanIndentifier(start)

		if literal == "let" {
			return tokens.Token{Type: tokens.LET, Literal: literal}, nil
		}

		return tokens.Token{Type: tokens.IDENTIFIER, Literal: literal}, nil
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
	case '=':
		return getToken(tokens.EQUAL, char), nil
	case ';':
		return getToken(tokens.SIMICOLON, char), nil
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
