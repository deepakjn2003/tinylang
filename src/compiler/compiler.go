package compiler

import (
	"github.com/deepakjn2003/tinylang/src/parser"
	"github.com/deepakjn2003/tinylang/src/tokens"
)

type compiler struct {
	instructions []Instruction
}

func NewCompiler() *compiler {
	return &compiler{}
}

func (c *compiler) Compile(expr parser.Expr) []Instruction {
	c.instructions = make([]Instruction, 0)
	c.emit(expr)
	return c.instructions
}

func (c *compiler) emit(expr parser.Expr) {
	switch v := expr.(type) {
	case parser.NumberLiteral:
		c.addOperation(Instruction{OpPushInt, v.Value})
	case parser.Binary:
		c.emit(v.Left)
		c.emit(v.Right)
		c.addOperation(Instruction{Opcode: getOpcode(v.Operator)})
	}
}

func (c *compiler) addOperation(inst Instruction) {
	c.instructions = append(c.instructions, inst)
}

func getOpcode(token tokens.Token) OpCode {
	switch token.Type {
	case tokens.PLUS:
		return OpAdd
	case tokens.MINUS:
		return OpSub
	case tokens.STAR:
		return OpMul
	case tokens.SLASH:
		return OpDiv
	}

	return 0
}
