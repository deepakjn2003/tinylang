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
