package main

import (
	"fmt"
	"log"

	"github.com/deepakjn2003/tinylang/src/compiler"
	"github.com/deepakjn2003/tinylang/src/lexer"
	"github.com/deepakjn2003/tinylang/src/machine"
	"github.com/deepakjn2003/tinylang/src/parser"
	"github.com/deepakjn2003/tinylang/src/tokens"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	source := "let x = (1 * (2 + 3)) / (5 * 1);\nx + 1;"

	tkns, program, instructions, err := compile(source)
	if err != nil {
		return err
	}

	for _, token := range tkns {
		fmt.Println(token)
	}

	for _, statement := range program {
		fmt.Println(statement)
	}

	for _, instruction := range instructions {
		fmt.Println(instruction)
	}

	result, err := machine.NewVM().Run(instructions)
	if err != nil {
		return err
	}

	fmt.Println("result:", result)
	return nil
}

func compile(source string) ([]tokens.Token, []parser.Statement, []compiler.Instruction, error) {
	tkns, err := lexer.ScanTokens(source)
	if err != nil {
		return nil, nil, nil, err
	}

	program, err := parser.NewParser(tkns).Parse()
	if err != nil {
		return nil, nil, nil, err
	}

	instructions, err := compiler.NewCompiler().Compile(program)
	if err != nil {
		return nil, nil, nil, err
	}

	return tkns, program, instructions, nil
}

func eval(source string) (int, error) {
	_, _, instructions, err := compile(source)
	if err != nil {
		return 0, err
	}

	return machine.NewVM().Run(instructions)
}
