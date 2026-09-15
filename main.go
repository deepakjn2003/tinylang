package main

import (
	"fmt"
	"log"

	"github.com/deepakjn2003/tinylang/src/compiler"
	"github.com/deepakjn2003/tinylang/src/lexer"
	"github.com/deepakjn2003/tinylang/src/machine"
	"github.com/deepakjn2003/tinylang/src/parser"
)

func main() {
	str_1 := "let x =  (1 * (2 + 3)) / (5*1) "

	tkns, err := lexer.ScanTokens(str_1)
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range tkns {
		fmt.Println(token)
	}

	p := parser.NewParser(tkns)
	expr, err := p.Parse()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(expr)

	comp := compiler.NewCompiler()
	instructions := comp.Compile(expr)

	for _, instruction := range instructions {
		fmt.Println(instruction)
	}

	vm := machine.NewVM()

	result := vm.Run(instructions)

	fmt.Println("result: " + fmt.Sprint(result) + "\n")
}
