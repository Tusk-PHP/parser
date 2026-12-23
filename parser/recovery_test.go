package parser

import (
	"slices"
	"strings"
	"testing"

	"github.com/Tusk-PHP/parser/ast"
	"github.com/Tusk-PHP/parser/token"
)

func methodNames(src string) []string {
	var names []string
	ast.Walk(Parse(src, token.Latest), func(n ast.Node) bool {
		if m, ok := n.(*ast.Method); ok && m.Name != nil {
			names = append(names, m.Name.Text(src))
		}
		return true
	})
	return names
}

func TestAnUnclosedBlockKeepsTheMembersAfterIt(t *testing.T) {
	const class = `<?php
class A {
    public function first() {
        return $a;
    }
    protected function second(): int {
        return 2;
    }
    private static function third() {}
}
`
	want := []string{"first", "second", "third"}
	for _, c := range []struct{ name, old, new string }{
		{"complete", "return $a;", "return $a;"},
		{"if", "return $a;", "if ($a) {"},
		{"else", "return $a;", "if ($a) { b(); } else {"},
		{"nested loops", "return $a;", "while ($a) { foreach ($a as $b) {"},
		{"try", "return $a;", "try {"},
		{"switch", "return $a;", "switch ($a) { case 1: b();"},
		{"alternative syntax", "return $a;", "if ($a): b();"},
		{"closure", "return $a;", "$f = function () {"},
		{"method brace", "return $a;\n    }", "return $a;"},
	} {
		src := strings.Replace(class, c.old, c.new, 1)
		if got := methodNames(src); !slices.Equal(got, want) {
			t.Errorf("%s: methods %v, want %v", c.name, got, want)
		}
		if clean := len(Parse(src, token.Latest).Errors) == 0; clean != (c.name == "complete") {
			t.Errorf("%s: clean = %v", c.name, clean)
		}
		checkTree(t, src, token.Latest)
	}
}

func TestAnUnclosedBlockInAnAnonymousClassKeepsBothClassesMembers(t *testing.T) {
	src := `<?php
class A {
    public function first() {
        $x = new class {
            public function inner() { if ($a) {
            public function last() {}
        };
    }
    public function second() {}
}
`
	if got, want := methodNames(src), []string{"first", "inner", "last", "second"}; !slices.Equal(got, want) {
		t.Errorf("methods %v, want %v", got, want)
	}
}

// Outside a class a visibility modifier starts no member, so the statements
// after it stay in the block.
func TestAVisibilityModifierOutsideAClassDoesNotEndTheBlock(t *testing.T) {
	src := "<?php\nclass A { public function f() {} }\nfunction g() {\n    public $x;\n    return 1;\n}\n"
	file := Parse(src, token.Latest)
	if len(file.Errors) == 0 || len(file.Stmts) != 2 {
		t.Fatalf("got %d statements, errors %v", len(file.Stmts), file.Errors)
	}
	body := file.Stmts[1].(*ast.FunctionDecl).Body.Stmts
	if _, ok := body[len(body)-1].(*ast.Return); !ok {
		t.Errorf("the function ends with %T", body[len(body)-1])
	}
}
