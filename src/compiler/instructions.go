package compiler

import "fmt"

type OpCode byte

const (
	OpAdd OpCode = iota + 1
	OpSub
	OpMul
	OpDiv

	// store instructions
	OpPushInt
)

type Instruction struct {
	Opcode  OpCode
	Operand int
}

func (i Instruction) String() string {
	switch i.Opcode {
	case OpAdd:
		return "ADD"
	case OpSub:
		return "SUB"
	case OpMul:
		return "MUL"
	case OpDiv:
		return "DIV"
	case OpPushInt:
		return fmt.Sprintf("PUSH_INT %d", i.Operand)
	}

	return ""
}
