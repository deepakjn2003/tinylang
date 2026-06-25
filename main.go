package main

import (
	"fmt"
	"log"

	"github.com/deepakjn2003/tinylang/src/lexer"
)

func main() {
	str_1 := "     1 + 2"

	tokens, err := lexer.ScanTokens(str_1)
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range tokens {
		fmt.Println(token)
	}
}
