package parser_test

import (
	"fmt"

	"github.com/Tusk-PHP/parser/ast"
	"github.com/Tusk-PHP/parser/parser"
	"github.com/Tusk-PHP/parser/token"
)

func Example() {
	src := "<?php\nclass Invoice {}\nclass Order extends {}\n"
	file := parser.Parse(src, token.PHP84)
	for _, e := range file.Errors {
		fmt.Println(e.Start, e.Message)
	}
	ast.Walk(file, func(n ast.Node) bool {
		if c, ok := n.(*ast.ClassDecl); ok {
			fmt.Println(c.Name.Text(src))
		}
		return true
	})
	// Output:
	// 43 syntax error, unexpected '{', expected a name
	// Invoice
	// Order
}
