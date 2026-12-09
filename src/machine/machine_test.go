package machine_test

import (
	"strings"
	"testing"

	"github.com/deepakjn2003/tinylang/src/compiler"
	"github.com/deepakjn2003/tinylang/src/machine"
)

func run(t *testing.T, program ...compiler.Instruction) (int, error) {
	t.Helper()

	return machine.NewVM().Run(program)
}

func TestRun(t *testing.T) {
	push := func(value int) compiler.Instruction {
		return compiler.Instruction{Opcode: compiler.OpPushInt, Operand: value}
	}

	tests := []struct {
		name    string
		program []compiler.Instruction
		want    int
	}{
		{
			name:    "addition",
			program: []compiler.Instruction{push(1), push(2), {Opcode: compiler.OpAdd}},
			want:    3,
		},
		{
			name:    "subtraction order matters",
			program: []compiler.Instruction{push(10), push(3), {Opcode: compiler.OpSub}},
			want:    7,
		},
		{
			name:    "multiplication",
			program: []compiler.Instruction{push(4), push(5), {Opcode: compiler.OpMul}},
			want:    20,
		},
		{
			name:    "division",
			program: []compiler.Instruction{push(7), push(2), {Opcode: compiler.OpDiv}},
			want:    3,
		},
		{
			name:    "negation",
			program: []compiler.Instruction{push(5), {Opcode: compiler.OpNeg}},
			want:    -5,
		},
		{
			name: "globals round trip",
			program: []compiler.Instruction{
				push(42),
				{Opcode: compiler.OpStoreGlobal, Operand: 0},
				{Opcode: compiler.OpLoadGlobal, Operand: 0},
			},
			want: 42,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := run(t, test.program...)
			if err != nil {
				t.Fatalf("Run returned error: %v", err)
			}

			if got != test.want {
				t.Fatalf("Run = %d, want %d", got, test.want)
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name    string
		program []compiler.Instruction
		want    string
	}{
		{
			name:    "division by zero",
			program: []compiler.Instruction{{Opcode: compiler.OpPushInt, Operand: 1}, {Opcode: compiler.OpPushInt}, {Opcode: compiler.OpDiv}},
			want:    "division by zero",
		},
		{
			name:    "stack underflow",
			program: []compiler.Instruction{{Opcode: compiler.OpAdd}},
			want:    "stack underflow",
		},
		{
			name:    "pop on empty stack",
			program: []compiler.Instruction{{Opcode: compiler.OpPop}},
			want:    "stack underflow",
		},
		{
			name:    "too many values left on the stack",
			program: []compiler.Instruction{{Opcode: compiler.OpPushInt, Operand: 1}, {Opcode: compiler.OpPushInt, Operand: 2}},
			want:    "expected 1",
		},
		{
			name:    "no value left on the stack",
			program: []compiler.Instruction{},
			want:    "expected 1",
		},
		{
			name:    "unknown opcode",
			program: []compiler.Instruction{{Opcode: compiler.OpCode(200)}},
			want:    "unknown opcode",
		},
		{
			name:    "load from unset global",
			program: []compiler.Instruction{{Opcode: compiler.OpLoadGlobal, Operand: 3}},
			want:    "out of range",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := run(t, test.program...)
			if err == nil {
				t.Fatal("Run returned nil error")
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error %q does not contain %q", err, test.want)
			}
		})
	}
}
