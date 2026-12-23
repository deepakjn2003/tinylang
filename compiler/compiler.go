package compiler

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/parser"
	"github.com/deepakjn2003/tinylang/tokens"
)

type compiler struct {
	instructions []Instruction
	globals      map[string]int
}

func NewCompiler() *compiler {
	return &compiler{}
}

// Compile turns a parsed program into a flat list of instructions.
//
// A program's value is the value of its final statement, provided that
// statement is an expression. Expression statements in any other position are
// evaluated and discarded, so the VM always finishes with exactly one value on
// the stack.
func (c *compiler) Compile(program []parser.Statement) ([]Instruction, error) {
	c.instructions = make([]Instruction, 0)
	c.globals = make(map[string]int)

	for index, statement := range program {
		last := index == len(program)-1

		if err := c.compileStatement(statement, last); err != nil {
			return nil, err
		}
	}

	return c.instructions, nil
}

func (c *compiler) compileStatement(statement parser.Statement, last bool) error {
	switch v := statement.(type) {
	case parser.VarDeclaration:
		if err := c.emitExpr(v.Initializer); err != nil {
			return err
		}

		slot := c.declareGlobal(v.Name)
		c.addOperation(Instruction{Opcode: OpStoreGlobal, Operand: slot})

	case parser.ExpressionStmt:
		if err := c.emitExpr(v.Expression); err != nil {
			return err
		}

		if !last {
			c.addOperation(Instruction{Opcode: OpPop})
		}

	case parser.AssignStmt:
		slot, ok := c.globals[v.Name]
		if !ok {
			return fmt.Errorf("cannot assign to an undefined variable")
		}
		if err := c.emitExpr(v.Value); err != nil {
			return err
		}

		c.addOperation(Instruction{Opcode: OpStoreGlobal, Operand: slot})

	default:
		return fmt.Errorf("cannot compile statement %T", statement)
	}

	return nil
}

func (c *compiler) emitExpr(expr parser.Expr) error {
	switch v := expr.(type) {
	case parser.NumberLiteral:
		c.addOperation(Instruction{Opcode: OpPushInt, Operand: v.Value})

	case parser.Variable:
		slot, ok := c.globals[v.Name]
		if !ok {
			return fmt.Errorf("undefined variable %q", v.Name)
		}
		c.addOperation(Instruction{Opcode: OpLoadGlobal, Operand: slot})

	case parser.Unary:
		if err := c.emitExpr(v.Operand); err != nil {
			return err
		}

		switch v.Operator.Type {
		case tokens.MINUS:
			c.addOperation(Instruction{Opcode: OpNeg})
		default:
			return fmt.Errorf("unsupported unary operator %q", v.Operator.Literal)
		}

	case parser.Binary:
		if err := c.emitExpr(v.Left); err != nil {
			return err
		}

		if err := c.emitExpr(v.Right); err != nil {
			return err
		}

		opcode, err := getOpcode(v.Operator)
		if err != nil {
			return err
		}
		c.addOperation(Instruction{Opcode: opcode})

	default:
		return fmt.Errorf("cannot compile expression %T", expr)
	}

	return nil
}

func (c *compiler) declareGlobal(name string) int {
	if slot, ok := c.globals[name]; ok {
		return slot
	}

	slot := len(c.globals)
	c.globals[name] = slot
	return slot
}

func (c *compiler) addOperation(inst Instruction) {
	c.instructions = append(c.instructions, inst)
}

func getOpcode(token tokens.Token) (OpCode, error) {
	switch token.Type {
	case tokens.PLUS:
		return OpAdd, nil
	case tokens.MINUS:
		return OpSub, nil
	case tokens.STAR:
		return OpMul, nil
	case tokens.SLASH:
		return OpDiv, nil
	}

	return 0, fmt.Errorf("unsupported binary operator %q", token.Literal)
}
