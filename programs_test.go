package main

import (
	"strings"
	"testing"
)

func TestEval(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{
			name:   "arithmetic precedence",
			source: "1 + 2 * 3;",
			want:   7,
		},
		{
			name:   "parentheses",
			source: "(1 + 2) * 3;",
			want:   9,
		},
		{
			name:   "unary minus",
			source: "-5 + 2;",
			want:   -3,
		},
		{
			name:   "variables",
			source: "let x = 2;\nlet y = 3;\nx * y;",
			want:   6,
		},
		{
			name:   "redeclaration uses the previous value",
			source: "let x = 1;\nlet x = x + 4;\nx;",
			want:   5,
		},
		{
			name:   "sample program",
			source: "let x = (1 * (2 + 3)) / (5 * 1);\nx + 1;",
			want:   2,
		},
		{
			name:   "assignment updates a variable",
			source: "let x = 1;\nx = 2;\nx;",
			want:   2,
		},
		{
			name:   "assignment reads the old value",
			source: "let x = 2;\nx = x + 3;\nx;",
			want:   5,
		},
		{
			name:   "assignment from another variable",
			source: "let x = 2;\nlet y = 5;\nx = y * 2;\nx;",
			want:   10,
		},
		{
			name:   "multiple assignments",
			source: "let x = 1;\nx = x + 1;\nx = x * 3;\nx;",
			want:   6,
		},
		{
			name:   "assignment with unary minus",
			source: "let x = 5;\nx = -x;\nx;",
			want:   -5,
		},
		{
			name:   "swap variables with a temporary",
			source: "let a = 1;\nlet b = 2;\nlet t = a;\na = b;\nb = t;\na * 10 + b;",
			want:   21,
		},
		{
			name:   "updated variables in later operations",
			source: "let x = 2;\nlet y = 3;\nx = x + y;\ny = x * y;\nx + y;",
			want:   20,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := eval(test.source)
			if err != nil {
				t.Fatalf("eval(%q) returned error: %v", test.source, err)
			}

			if got != test.want {
				t.Fatalf("eval(%q) = %d, want %d", test.source, got, test.want)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "lexer error",
			source: "1 @ 2;",
			want:   "unexpected character",
		},
		{
			name:   "parser error",
			source: "1 +;",
			want:   "expected expression",
		},
		{
			name:   "compiler error",
			source: "y;",
			want:   "undefined variable",
		},
		{
			name:   "runtime error",
			source: "1 / 0;",
			want:   "division by zero",
		},
		{
			name:   "assignment to undefined variable",
			source: "x = 1;\nx;",
			want:   "cannot assign to an undefined variable",
		},
		{
			name:   "undefined variable in assignment value",
			source: "let x = 1;\nx = y;\nx;",
			want:   `undefined variable "y"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := eval(test.source)
			if err == nil {
				t.Fatalf("eval(%q) returned nil error", test.source)
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error %q does not contain %q", err, test.want)
			}
		})
	}
}
