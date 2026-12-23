package compiler_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/deepakjn2003/tinylang/compiler"
	"github.com/deepakjn2003/tinylang/lexer"
	"github.com/deepakjn2003/tinylang/parser"
)

func compile(t *testing.T, source string) ([]compiler.Instruction, error) {
	t.Helper()

	tkns, err := lexer.ScanTokens(source)
	if err != nil {
		t.Fatalf("ScanTokens(%q) returned error: %v", source, err)
	}

	program, err := parser.NewParser(tkns).Parse()
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", source, err)
	}

	return compiler.NewCompiler().Compile(program)
}

func pushInt(value int) compiler.Instruction {
	return compiler.Instruction{Opcode: compiler.OpPushInt, Operand: value}
}

func op(opcode compiler.OpCode) compiler.Instruction {
	return compiler.Instruction{Opcode: opcode}
}

func global(opcode compiler.OpCode, slot int) compiler.Instruction {
	return compiler.Instruction{Opcode: opcode, Operand: slot}
}

func TestCompile(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []compiler.Instruction
	}{
		{
			name:   "precedence",
			source: "1 + 2 * 3;",
			want: []compiler.Instruction{
				pushInt(1),
				pushInt(2),
				pushInt(3),
				op(compiler.OpMul),
				op(compiler.OpAdd),
			},
		},
		{
			name:   "subtraction is left associative",
			source: "10 - 3 - 2;",
			want: []compiler.Instruction{
				pushInt(10),
				pushInt(3),
				op(compiler.OpSub),
				pushInt(2),
				op(compiler.OpSub),
			},
		},
		{
			name:   "variable declaration and reference",
			source: "let x = 1;\nx;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
			},
		},
		{
			name:   "variables get distinct slots",
			source: "let x = 1;\nlet y = 2;\nx + y;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				pushInt(2),
				global(compiler.OpStoreGlobal, 1),
				global(compiler.OpLoadGlobal, 0),
				global(compiler.OpLoadGlobal, 1),
				op(compiler.OpAdd),
			},
		},
		{
			name:   "redeclaration reuses the slot",
			source: "let x = 1;\nlet x = 2;\nx;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				pushInt(2),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
			},
		},
		{
			name:   "non-final expression statements are popped",
			source: "1;\n2;",
			want: []compiler.Instruction{
				pushInt(1),
				op(compiler.OpPop),
				pushInt(2),
			},
		},
		{
			name:   "unary minus",
			source: "-1;",
			want: []compiler.Instruction{
				pushInt(1),
				op(compiler.OpNeg),
			},
		},
		{
			name:   "assignment updates an existing slot",
			source: "let x = 1;\nx = 2;\nx;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				pushInt(2),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
			},
		},
		{
			name:   "assignment can read the variable being updated",
			source: "let x = 1;\nx = x + 2;\nx;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
				pushInt(2),
				op(compiler.OpAdd),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
			},
		},
		{
			name:   "assignment uses the correct slot for another variable",
			source: "let x = 1;\nlet y = 2;\nx = y * 3;\nx;",
			want: []compiler.Instruction{
				pushInt(1),
				global(compiler.OpStoreGlobal, 0),
				pushInt(2),
				global(compiler.OpStoreGlobal, 1),
				global(compiler.OpLoadGlobal, 1),
				pushInt(3),
				op(compiler.OpMul),
				global(compiler.OpStoreGlobal, 0),
				global(compiler.OpLoadGlobal, 0),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compile(t, test.source)
			if err != nil {
				t.Fatalf("Compile(%q) returned error: %v", test.source, err)
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Compile(%q)\n got: %v\nwant: %v", test.source, got, test.want)
			}
		})
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "undefined variable",
			source: "y + 1;",
			want:   `undefined variable "y"`,
		},
		{
			name:   "undefined variable in initializer",
			source: "let x = y;",
			want:   `undefined variable "y"`,
		},
		{
			name:   "assignment to undefined variable",
			source: "x = 1;\nx;",
			want:   "cannot assign to an undefined variable",
		},
		{
			name:   "assignment before declaration",
			source: "x = 1;\nlet x = 2;\nx;",
			want:   "cannot assign to an undefined variable",
		},
		{
			name:   "undefined variable in assignment value",
			source: "let x = 1;\nx = y + 1;\nx;",
			want:   `undefined variable "y"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := compile(t, test.source)
			if err == nil {
				t.Fatalf("Compile(%q) returned nil error", test.source)
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error %q does not contain %q", err, test.want)
			}
		})
	}
}
