package lexer

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/tokens"
)

var (
	keywordsTable = map[string]tokens.TokenType{
		"let": tokens.LET,
	}
)

type Lexer struct {
	currentPosition int
	line            int
	column          int
	input           string
	tokens          []tokens.Token
}

func ScanTokens(input string) ([]tokens.Token, error) {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 1,
		tokens: make([]tokens.Token, 0),
	}

	for !l.isAtEnd() {
		token, err := l.scanNextToken()
		if err != nil {
			return nil, err
		}

		if token.Type == tokens.EOF {
			break
		}

		l.tokens = append(l.tokens, token)
	}

	l.tokens = append(l.tokens, newToken(tokens.EOF, "", l.line, l.column))
	return l.tokens, nil
}

func (l *Lexer) isAtEnd() bool {
	return l.currentPosition >= len(l.input)
}

// advance consumes and returns the current byte, keeping line/column in sync.
func (l *Lexer) advance() byte {
	if l.isAtEnd() {
		return 0
	}

	ch := l.input[l.currentPosition]
	l.currentPosition++

	if ch == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}

	return ch
}

// peek returns the current byte without consuming it. At the end of the input
// it returns 0, which matches no digit, letter or punctuation.
func (l *Lexer) peek() byte {
	if l.isAtEnd() {
		return 0
	}

	return l.input[l.currentPosition]
}

func (l *Lexer) scanNumber() string {
	start := l.currentPosition

	for isDigit(l.peek()) {
		l.advance()
	}

	return l.input[start:l.currentPosition]
}

func (l *Lexer) scanIdentifier() string {
	start := l.currentPosition

	for isIdentifierPart(l.peek()) {
		l.advance()
	}

	return l.input[start:l.currentPosition]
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

func isIdentifierStart(ch byte) bool {
	return isLetter(ch) || ch == '_'
}

func isIdentifierPart(ch byte) bool {
	return isLetter(ch) || isDigit(ch) || ch == '_'
}

func (l *Lexer) scanNextToken() (tokens.Token, error) {
	for isBlank(l.peek()) {
		l.advance()
	}

	if l.isAtEnd() {
		return newToken(tokens.EOF, "", l.line, l.column), nil
	}

	line, column := l.line, l.column

	if isDigit(l.peek()) {
		return newToken(tokens.NUMBER, l.scanNumber(), line, column), nil
	}

	if isIdentifierStart(l.peek()) {
		literal := l.scanIdentifier()

		if token, ok := keywordsTable[literal]; ok {
			return newToken(token, literal, line, column), nil
		}

		return newToken(tokens.IDENTIFIER, literal, line, column), nil
	}

	char := l.advance()

	switch char {
	case '+':
		return newToken(tokens.PLUS, string(char), line, column), nil
	case '-':
		return newToken(tokens.MINUS, string(char), line, column), nil
	case '*':
		return newToken(tokens.STAR, string(char), line, column), nil
	case '/':
		return newToken(tokens.SLASH, string(char), line, column), nil
	case '(':
		return newToken(tokens.OPEN_PAREN, string(char), line, column), nil
	case ')':
		return newToken(tokens.CLOSE_PAREN, string(char), line, column), nil
	case '=':
		return newToken(tokens.EQUAL, string(char), line, column), nil
	case ';':
		return newToken(tokens.SEMICOLON, string(char), line, column), nil
	}

	return tokens.Token{}, fmt.Errorf(
		"line %d:%d: unexpected character %q",
		line, column, char,
	)
}

func newToken(typ tokens.TokenType, literal string, line, column int) tokens.Token {
	return tokens.Token{
		Type:    typ,
		Literal: literal,
		Line:    line,
		Column:  column,
	}
}
