package compiler

import "fmt"

type OpCode byte

const (
	OpAdd OpCode = iota + 1
	OpSub
	OpMul
	OpDiv
	OpNeg

	// stack instructions
	OpPushInt
	OpPop

	// variable instructions
	OpLoadGlobal
	OpStoreGlobal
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
	case OpNeg:
		return "NEG"
	case OpPushInt:
		return fmt.Sprintf("PUSH_INT %d", i.Operand)
	case OpPop:
		return "POP"
	case OpLoadGlobal:
		return fmt.Sprintf("LOAD_GLOBAL %d", i.Operand)
	case OpStoreGlobal:
		return fmt.Sprintf("STORE_GLOBAL %d", i.Operand)
	}

	return fmt.Sprintf("UNKNOWN(%d)", i.Opcode)
}
