package machine

import (
	"slices"

	"github.com/deepakjn2003/tinylang/src/compiler"
)

type CallFrame struct {
	ReturnAddress int
	Locals        []int
}

type VM struct {
	stack     []int
	callStack []CallFrame
}

func NewVM() *VM {
	return &VM{
		stack:     make([]int, 0),
		callStack: make([]CallFrame, 0),
	}
}

func (vm *VM) execute(inst compiler.Instruction) (int, bool) {

	switch inst.Opcode {

	case compiler.OpPushInt:
		vm.stack = append(vm.stack, inst.Operand)

	case compiler.OpAdd:
		right := vm.pop()
		left := vm.pop()
		vm.stack = append(vm.stack, left+right)

	case compiler.OpSub:
		right := vm.pop()
		left := vm.pop()
		vm.stack = append(vm.stack, left-right)

	case compiler.OpMul:
		right := vm.pop()
		left := vm.pop()
		vm.stack = append(vm.stack, left*right)

	case compiler.OpDiv:
		right := vm.pop()
		left := vm.pop()
		vm.stack = append(vm.stack, left/right)

		// case compiler.OpJump:
		// 	return inst.Operand, true
	}

	return 0, false
}

func (vm *VM) Run(program []compiler.Instruction) []int {
	vm.stack = vm.stack[:0]
	vm.callStack = vm.callStack[:0]

	ip := 0

	for ip < len(program) {
		next, jumped := vm.execute(program[ip])

		if jumped {
			ip = next
		} else {
			ip++
		}
	}

	return slices.Clone(vm.stack)
}

func (vm *VM) pop() int {
	if len(vm.stack) == 0 {
		panic("stack underflow")
	}

	last := len(vm.stack) - 1
	value := vm.stack[last]

	vm.stack = vm.stack[:last]

	return value
}
