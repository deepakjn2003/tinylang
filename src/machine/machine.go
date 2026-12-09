package machine

import (
	"fmt"

	"github.com/deepakjn2003/tinylang/src/compiler"
)

type VM struct {
	stack   []int
	globals []int
}

func NewVM() *VM {
	return &VM{
		stack:   make([]int, 0),
		globals: make([]int, 0),
	}
}

// Run executes program and returns the single value it leaves behind.
func (vm *VM) Run(program []compiler.Instruction) (int, error) {
	vm.stack = vm.stack[:0]
	vm.globals = vm.globals[:0]

	for ip := 0; ip < len(program); ip++ {
		if err := vm.execute(program[ip]); err != nil {
			return 0, fmt.Errorf("instruction %d (%s): %w", ip, program[ip], err)
		}
	}

	if len(vm.stack) != 1 {
		return 0, fmt.Errorf(
			"program finished with %d values on the stack, expected 1",
			len(vm.stack),
		)
	}

	return vm.stack[0], nil
}

func (vm *VM) execute(inst compiler.Instruction) error {
	switch inst.Opcode {
	case compiler.OpPushInt:
		vm.push(inst.Operand)

	case compiler.OpPop:
		if _, err := vm.pop(); err != nil {
			return err
		}

	case compiler.OpNeg:
		value, err := vm.pop()
		if err != nil {
			return err
		}
		vm.push(-value)

	case compiler.OpAdd, compiler.OpSub, compiler.OpMul, compiler.OpDiv:
		right, err := vm.pop()
		if err != nil {
			return err
		}

		left, err := vm.pop()
		if err != nil {
			return err
		}

		switch inst.Opcode {
		case compiler.OpAdd:
			vm.push(left + right)
		case compiler.OpSub:
			vm.push(left - right)
		case compiler.OpMul:
			vm.push(left * right)
		case compiler.OpDiv:
			if right == 0 {
				return fmt.Errorf("division by zero")
			}
			vm.push(left / right)
		}

	case compiler.OpLoadGlobal:
		if inst.Operand < 0 || inst.Operand >= len(vm.globals) {
			return fmt.Errorf("global slot %d is out of range", inst.Operand)
		}
		vm.push(vm.globals[inst.Operand])

	case compiler.OpStoreGlobal:
		value, err := vm.pop()
		if err != nil {
			return err
		}

		if inst.Operand < 0 {
			return fmt.Errorf("invalid global slot %d", inst.Operand)
		}

		for len(vm.globals) <= inst.Operand {
			vm.globals = append(vm.globals, 0)
		}
		vm.globals[inst.Operand] = value

	default:
		return fmt.Errorf("unknown opcode %d", inst.Opcode)
	}

	return nil
}

func (vm *VM) push(value int) {
	vm.stack = append(vm.stack, value)
}

func (vm *VM) pop() (int, error) {
	if len(vm.stack) == 0 {
		return 0, fmt.Errorf("stack underflow")
	}

	last := len(vm.stack) - 1
	value := vm.stack[last]

	vm.stack = vm.stack[:last]

	return value, nil
}
