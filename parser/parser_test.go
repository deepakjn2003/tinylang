package parser_test

import (
	"strings"
	"testing"

	"github.com/deepakjn2003/tinylang/lexer"
	"github.com/deepakjn2003/tinylang/parser"
)

func parse(t *testing.T, source string) []parser.Statement {
	t.Helper()

	tkns, err := lexer.ScanTokens(source)
	if err != nil {
		t.Fatalf("ScanTokens(%q) returned error: %v", source, err)
	}

	program, err := parser.NewParser(tkns).Parse()
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", source, err)
	}

	return program
}

func TestParseProgram(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "variable declaration and expression statement",
			input: "let x = 1 + 2 * 3;\nx - 4;",
			want: []string{
				"let x = (+ 1 (* 2 3));",
				"(- x 4);",
			},
		},
		{
			name:  "parentheses override precedence",
			input: "(1 + 2) * 3;",
			want:  []string{"(* (+ 1 2) 3);"},
		},
		{
			name:  "unary minus binds tighter than multiplication",
			input: "-2 * -3;",
			want:  []string{"(* (- 2) (- 3));"},
		},
		{
			name:  "variable references",
			input: "let answer = foo_1 + bar2;\nanswer;",
			want: []string{
				"let answer = (+ foo_1 bar2);",
				"answer;",
			},
		},
		{
			name:  "simple assignment",
			input: "x = 1;",
			want:  []string{"x = 1;"},
		},
		{
			name:  "assignment with expression",
			input: "x = 1 + 2 * 3;",
			want:  []string{"x = (+ 1 (* 2 3));"},
		},
		{
			name:  "assignment reads the variable being updated",
			input: "let x = 1;\nx = x + 1;",
			want: []string{
				"let x = 1;",
				"x = (+ x 1);",
			},
		},
		{
			name:  "assignment with identifier characters",
			input: "foo_1 = bar2;",
			want:  []string{"foo_1 = bar2;"},
		},
		{
			name:  "identifier followed by semicolon is not assignment",
			input: "x;",
			want:  []string{"x;"},
		},
		{
			name:  "identifier followed by operator is not assignment",
			input: "x + 1;",
			want:  []string{"(+ x 1);"},
		},
		{
			name:  "assignment followed by expression statement",
			input: "x = y;\nx;",
			want: []string{
				"x = y;",
				"x;",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := parse(t, test.input)

			got := make([]string, 0, len(program))
			for _, statement := range program {
				got = append(got, statement.String())
			}

			if len(got) != len(test.want) {
				t.Fatalf("Parse(%q) produced %d statements, want %d: %v", test.input, len(got), len(test.want), got)
			}

			for i := range test.want {
				if got[i] != test.want[i] {
					t.Fatalf("Parse(%q) statement %d = %q, want %q", test.input, i, got[i], test.want[i])
				}
			}
		})
	}
}

func TestParseProgramEmpty(t *testing.T) {
	program := parse(t, "")

	if len(program) != 0 {
		t.Fatalf("expected no statements, got %v", program)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "missing semicolon",
			input: "1 + 2",
			want:  []string{"line 1:6", "expected ';' after expression"},
		},
		{
			name:  "missing initializer",
			input: "let x = ;",
			want:  []string{"line 1:9", "expected expression"},
		},
		{
			name:  "missing variable name",
			input: "let = 1;",
			want:  []string{"line 1:5", "expected variable name"},
		},
		{
			name:  "unclosed parenthesis",
			input: "(1 + 2;",
			want:  []string{"line 1:7", "expected ')'"},
		},
		{
			name:  "trailing operator",
			input: "1 +;",
			want:  []string{"line 1:4", "expected expression"},
		},
		{
			name:  "missing assignment value",
			input: "x = ;",
			want:  []string{"line 1:5", "expected expression"},
		},
		{
			name:  "missing semicolon after assignment",
			input: "x = 1",
			want:  []string{"line 1:6", "expected ';' after assignment"},
		},
		{
			name:  "trailing token after assignment value",
			input: "x = 1 2;",
			want:  []string{"line 1:7", "expected ';' after assignment"},
		},
		{
			name:  "trailing operator in assignment value",
			input: "x = y +;",
			want:  []string{"line 1:8", "expected expression"},
		},
		{
			name:  "chained assignment is not supported",
			input: "x = y = 1;",
			want:  []string{"line 1:7", "expected ';' after assignment"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tkns, err := lexer.ScanTokens(test.input)
			if err != nil {
				t.Fatalf("ScanTokens(%q) returned error: %v", test.input, err)
			}

			_, err = parser.NewParser(tkns).Parse()
			if err == nil {
				t.Fatalf("Parse(%q) returned nil error", test.input)
			}

			for _, want := range test.want {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}
