# WIP: tinylang

A small language that I'm writing to learn how compilers work. It's in Go 
and goes from source text through a lexer, parser, compiler and a tiny
stack-based VM.

## Components

- `tokens/` token types and positions
- `lexer/` turns source-code(text) into tokens
- `parser/` recursive-descent parser that builds an AST
- `compiler/` compiles the AST to stack instructions
- `machine/` runs the instructions

## What works today

- Integer math: `+`, `-`, `*`, `/` with precedence, parentheses and unary minus
- Variables with `let`; redeclaring reuses the same slot
- Assignment to existing variables: `x = expression;`
- Compile error for undefined variables, runtime error for division by zero
- Lexer and parser errors report line and column

## Grammar

```text
program     -> statement* EOF
statement   -> "let" IDENTIFIER "=" expression ";"
             | IDENTIFIER "=" expression ";"
             | expression ";"
expression  -> term ( ( "+" | "-" ) term )*
term        -> factor ( ( "*" | "/" ) factor )*
factor      -> "-" factor | NUMBER | IDENTIFIER | "(" expression ")"
```

## Example

```text
let a = 1;
let b = 2;
let t = a;
a = b;
b = t;
a * 10 + b;
```

This evaluates to `21`.

## Running

```sh
go run .
go test ./...
```

`main.go` currently runs a fixed program and prints the tokens, AST, compiled
instructions and result. There's no file input or REPL yet.
