package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Tusk-PHP/parser/ast"
	"github.com/Tusk-PHP/parser/token"
)

func TestEveryLineBreakParsesTheSame(t *testing.T) {
	src := "<?php\n$this->\nforeach ($a as $b) {}\nparent::\nself::\n$x = 1;\n"
	shape := func(src string) string {
		var b strings.Builder
		file := Parse(src, token.Latest)
		ast.Walk(file, func(n ast.Node) bool {
			b.WriteString(fmt.Sprintf("%T", n))
			b.WriteByte(' ')
			return true
		})
		return b.String()
	}
	want := shape(src)
	for _, br := range []string{"\r\n", "\r"} {
		if got := shape(strings.ReplaceAll(src, "\n", br)); got != want {
			t.Errorf("with %q:\n got %s\nwant %s", br, got, want)
		}
	}
}

// PHP skips a shebang up to a \n: a lone \r doesn't end it.
func TestOnlyANewlineEndsAShebang(t *testing.T) {
	for src, want := range map[string]string{
		"#!php\n<?php $a;":       "#!php\n",
		"#!php\r\n<?php $a;":     "#!php\r\n",
		"#!php\rhtml\n<?php $a;": "#!php\rhtml\n",
		"#!php\rhtml":            "#!php\rhtml",
	} {
		if got := Parse(src, token.Latest).Shebang.Text(src); got != want {
			t.Errorf("%q: shebang %q, want %q", src, got, want)
		}
		checkTree(t, src, token.Latest)
	}
}
