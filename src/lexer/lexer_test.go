package lexer

import (
	"reflect"
	"strings"
	"testing"

	"github.com/deepakjn2003/tinylang/src/tokens"
)

func TestScanTokens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []tokens.Token
	}{
		{
			name:  "positions across lines",
			input: "let x = 1;\nx + 2;",
			want: []tokens.Token{
				{Type: tokens.LET, Literal: "let", Line: 1, Column: 1},
				{Type: tokens.IDENTIFIER, Literal: "x", Line: 1, Column: 5},
				{Type: tokens.EQUAL, Literal: "=", Line: 1, Column: 7},
				{Type: tokens.NUMBER, Literal: "1", Line: 1, Column: 9},
				{Type: tokens.SEMICOLON, Literal: ";", Line: 1, Column: 10},
				{Type: tokens.IDENTIFIER, Literal: "x", Line: 2, Column: 1},
				{Type: tokens.PLUS, Literal: "+", Line: 2, Column: 3},
				{Type: tokens.NUMBER, Literal: "2", Line: 2, Column: 5},
				{Type: tokens.SEMICOLON, Literal: ";", Line: 2, Column: 6},
				{Type: tokens.EOF, Literal: "", Line: 2, Column: 7},
			},
		},
		{
			name:  "identifiers may contain digits and underscores",
			input: "foo_1 bar2 _baz",
			want: []tokens.Token{
				{Type: tokens.IDENTIFIER, Literal: "foo_1", Line: 1, Column: 1},
				{Type: tokens.IDENTIFIER, Literal: "bar2", Line: 1, Column: 7},
				{Type: tokens.IDENTIFIER, Literal: "_baz", Line: 1, Column: 12},
				{Type: tokens.EOF, Literal: "", Line: 1, Column: 16},
			},
		},
		{
			name:  "every operator and parenthesis",
			input: "+-*/()=;",
			want: []tokens.Token{
				{Type: tokens.PLUS, Literal: "+", Line: 1, Column: 1},
				{Type: tokens.MINUS, Literal: "-", Line: 1, Column: 2},
				{Type: tokens.STAR, Literal: "*", Line: 1, Column: 3},
				{Type: tokens.SLASH, Literal: "/", Line: 1, Column: 4},
				{Type: tokens.OPEN_PAREN, Literal: "(", Line: 1, Column: 5},
				{Type: tokens.CLOSE_PAREN, Literal: ")", Line: 1, Column: 6},
				{Type: tokens.EQUAL, Literal: "=", Line: 1, Column: 7},
				{Type: tokens.SEMICOLON, Literal: ";", Line: 1, Column: 8},
				{Type: tokens.EOF, Literal: "", Line: 1, Column: 9},
			},
		},
		{
			name:  "whitespace only",
			input: " \t\r\n ",
			want: []tokens.Token{
				{Type: tokens.EOF, Literal: "", Line: 2, Column: 2},
			},
		},
		{
			name:  "empty input",
			input: "",
			want: []tokens.Token{
				{Type: tokens.EOF, Literal: "", Line: 1, Column: 1},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ScanTokens(test.input)
			if err != nil {
				t.Fatalf("ScanTokens(%q) returned error: %v", test.input, err)
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("ScanTokens(%q)\n got: %v\nwant: %v", test.input, got, test.want)
			}
		})
	}
}

func TestScanTokensAppendsExactlyOneEOF(t *testing.T) {
	got, err := ScanTokens("1")
	if err != nil {
		t.Fatalf("ScanTokens returned error: %v", err)
	}

	eofCount := 0
	for _, token := range got {
		if token.Type == tokens.EOF {
			eofCount++
		}
	}

	if eofCount != 1 {
		t.Fatalf("expected exactly 1 EOF token, got %d in %v", eofCount, got)
	}
}

func TestScanTokensUnexpectedCharacter(t *testing.T) {
	_, err := ScanTokens("1 @ 2")
	if err == nil {
		t.Fatal("expected an error for '@', got nil")
	}

	for _, want := range []string{"line 1:3", "'@'"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
}
