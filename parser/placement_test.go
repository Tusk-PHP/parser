package parser

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Tusk-PHP/parser/ast"
	"github.com/Tusk-PHP/parser/internal/phpref"
	"github.com/Tusk-PHP/parser/token"
)

const (
	misplacedUse       = "syntax error, unexpected 'use', it is only allowed at the top level of a file or namespace"
	misplacedConst     = "syntax error, unexpected 'const', it is only allowed at the top level of a file or namespace"
	misplacedNamespace = "syntax error, unexpected 'namespace', it is only allowed at the top level of a file"
	loneFunction       = "syntax error, unexpected 'function', a declaration here needs to be in braces"
	loneClass          = "syntax error, unexpected 'class', a declaration here needs to be in braces"
	loneAbstract       = "syntax error, unexpected 'abstract', a declaration here needs to be in braces"
	loneInterface      = "syntax error, unexpected 'interface', a declaration here needs to be in braces"
	staticType         = "static can't be the type of a property or parameter"
	notAVariable       = "expected a variable"
)

// Code PHP's parser refuses because of where it is, with the text the error
// covers; "" is valid.
var placementCases = []struct{ src, at, message string }{
	{"<?php function f() { use A; }", "use", misplacedUse},
	{"<?php class C { function f() { use A\\{B, C}; } }", "use", misplacedUse},
	{"<?php $f = function () { use function A\\b; };", "use", misplacedUse},
	{"<?php if (1) use A;", "use", misplacedUse},
	{"<?php if (1): else: use A; endif;", "use", misplacedUse},
	{"<?php while (1): use A; endwhile;", "use", misplacedUse},
	{"<?php switch (1) { case 1: use A; }", "use", misplacedUse},
	{"<?php declare(ticks=1) { use A; }", "use", misplacedUse},
	{"<?php try { use A; } finally { }", "use", misplacedUse},
	{"<?php { use A; }", "use", misplacedUse},
	{"<?php namespace N { if (1) { use A; } }", "use", misplacedUse},
	{"<?php while (1) { const X = 1; }", "const", misplacedConst},
	{"<?php function f() { const X = 1; }", "const", misplacedConst},
	{"<?php namespace N { { const X = 1; } }", "const", misplacedConst},
	{"<?php function f() { namespace B; }", "namespace", misplacedNamespace},
	{"<?php { namespace A; }", "namespace", misplacedNamespace},
	{"<?php if (1) { namespace A { } }", "namespace", misplacedNamespace},
	{"<?php if (1) function f() { }", "function", loneFunction},
	{"<?php while (1) class A { }", "class", loneClass},
	{"<?php if (1) { } else abstract class A { }", "abstract", loneAbstract},
	{"<?php foreach ($x as $y) for (;;) interface I { }", "interface", loneInterface},
	{"<?php if (1) { function f() { } class A { } } while (1): trait T { } endwhile; { interface I { } }", "", ""},
	{"<?php if (1) function () { }; if (1) $f = function () { }; if (1) new class { }; if (1) a: ;", "", ""},
	{"<?php use A; const X = 1; ?>\n<?php use B; { } use C; const Y = 2;", "", ""},
	{"<?php namespace N; use A; const X = 1; namespace M; use B;", "", ""},
	{"<?php namespace N { use A; const X = 1; function f() { } use B; } namespace { use C; }", "", ""},
	{"<?php function f() { return namespace\\g(); } $f = function () use ($x) { }; class C { use T; const X = 1; }", "", ""},

	{"<?php $x = [&1];", "1", notAVariable},
	{"<?php $x = ['k' => &1];", "1", notAVariable},
	{"<?php $x = array(&'a');", "'a'", notAVariable},
	{"<?php foreach ($x as &1) { }", "1", notAVariable},
	{"<?php foreach ($x as $k => &1) { }", "1", notAVariable},
	{"<?php foreach ($x as &[$a]) { }", "[$a]", notAVariable},
	{"<?php foreach ($x as 1) { }", "1", notAVariable},
	{"<?php foreach ($x as $a + 1) { }", "$a + 1", notAVariable},
	{"<?php foreach ($x as array($a)) { }", "array($a)", notAVariable},
	{"<?php foreach ($x as 1 => $v) { }", "1", notAVariable},
	{"<?php $x = [&$a, 'k' => &$a->b[0], &A::$b, &$$c, &f(), &$a->b()]; [&$a, [&$b]] = $x;", "", ""},
	{"<?php foreach ($x as &$a) { } foreach ($x as $k->a[0] => &$a['b']) { } foreach ($x as f()) { }", "", ""},
	{"<?php foreach ($x as [$a, [$b]]) { } foreach ($x as $k => list($a)) { } foreach ($x as [$a] => $b) { }", "", ""},
}

// static has been a return type since 8.0, and a class constant's since 8.3.
var staticTypeCases = []struct{ src, at, message string }{
	{"<?php class A { public ?static $x; }", "static", staticType},
	{"<?php class A { public int|static $x; }", "static", staticType},
	{"<?php class A { function f(?static $x) { } }", "static", staticType},
	{"<?php class A { function f(int|static $x) { } }", "static", staticType},
	{"<?php class A { function __construct(private ?static $x) { } }", "static", staticType},
	{"<?php class A { function f(): static { } function g(): ?static { } function h(): int|static { } }", "", ""},
	{"<?php class A { static $x; public static ?int $y; } $f = static fn(): static => 1;", "", ""},
}

func TestCodeInTheWrongPlaceIsAnError(t *testing.T) {
	check := func(src, at, message string, v token.Version) {
		t.Helper()
		errs := Parse(src, v).Errors
		switch {
		case message == "":
			if len(errs) != 0 {
				t.Errorf("%q on PHP %s: got %v, want no error", src, v, errs)
			}
		case len(errs) != 1 || errs[0].Message != message || errs[0].Text(src) != at:
			t.Errorf("%q on PHP %s: got %v, want %q at %q", src, v, errs, message, at)
		}
		checkTree(t, src, v)
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, c := range placementCases {
			check(c.src, c.at, c.message, v)
		}
		for _, c := range staticTypeCases {
			if v >= token.PHP80 {
				check(c.src, c.at, c.message, v)
			} else if len(Parse(c.src, v).Errors) == 0 {
				t.Errorf("%q on PHP %s: got no error", c.src, v)
			}
		}
	}
	check("<?php class A { const ?static X = null; }", "", "", token.PHP83)
}

func TestCodeInTheWrongPlaceAgreesWithPHP(t *testing.T) {
	sources := map[string]string{"constant": "<?php class A { const ?static X = null; }"}
	for i, c := range append(placementCases, staticTypeCases...) {
		sources[strconv.Itoa(i)] = c.src
	}
	for _, src := range []string{
		"<?php $x = [&$a + 1];", "<?php $x = [&$a = 1];", "<?php $x = [&new A];", "<?php $x = [&($a)];", "<?php $x = [&$a => 1];",
		"<?php $x = [&-$a];", "<?php foreach ($x as &$a = 1) { }", "<?php foreach ($x as &new A) { }", "<?php foreach ($x as ($a)) { }",
		"<?php foreach ($x as $a = 1) { }", "<?php foreach ($x as &f()) { }", "<?php foreach ($x as new A) { }", "<?php foreach ($x as A::B) { }",
		"<?php foreach ($x as A::B->c) { }", "<?php $x = [&A::B];", "<?php $x = [&A::B->c];", "<?php $x = [&(new A)->b];", "<?php $x = [&'a'[0]];",
		"<?php if (1) { __halt_compiler(); }", "<?php #[A] const X = 1;", "<?php function f() { #[A] const X = 1; }",
		"<?php if (1) function f() { }", "<?php while (1) { class A { } }", "<?php if (1) enum E { }", "<?php if (1) readonly class A { }", "<?php if (1) #[A] class B { }", "<?php if (1) #[A] function () { };",
		"<?php declare(ticks=1) function f() { }", "<?php do class A { } while (1);", "<?php if (1) a: function f() { }", "<?php a: function f() { }", "<?php a: use B;", "<?php } use A;",
	} {
		sources[src] = src
	}
	for _, php := range phpref.Versions(t) {
		compareWithPHP(t, php, sources)
	}
}

func TestDeeplyNestedReferencesAreAnErrorNotACrash(t *testing.T) {
	const levels = 3_000_000
	for _, src := range []string{
		"<?php $x = " + strings.Repeat("[&", levels),
		"<?php $x = " + strings.Repeat("[1 => &", levels),
		"<?php $x = " + strings.Repeat("array(&", levels),
		"<?php " + strings.Repeat("list(&", levels),
		"<?php $x = &" + strings.Repeat("[&", levels),
		"<?php foreach ($x as &" + strings.Repeat("[&", levels),
	} {
		errs := Parse(src, token.Latest).Errors
		if !slices.ContainsFunc(errs, func(e ast.Error) bool { return e.Message == "nesting is too deep to parse" }) {
			t.Errorf("%.40q: got %d errors, none about the nesting", src, len(errs))
		}
	}
	if errs := Parse("<?php $x = "+strings.Repeat("[", 1000)+"&$a"+strings.Repeat("]", 1000)+";", token.Latest).Errors; len(errs) != 0 {
		t.Errorf("realistic nesting parses: %v", errs)
	}
}

func TestMisplacedStatementsStayInTheTree(t *testing.T) {
	file := Parse("<?php function f() { use A\\B; const X = 1; g(); } h();", token.Latest)
	f := file.Stmts[0].(*ast.FunctionDecl)
	if got := stmtTypes(f.Body.Stmts); got != stmtTypes([]ast.Stmt{&ast.Use{}, &ast.Const{}, &ast.ExprStmt{}}) {
		t.Errorf("the function has %s", got)
	}
	if len(file.Stmts) != 2 || len(file.Errors) != 2 {
		t.Errorf("got %d statements and errors %v", len(file.Stmts), file.Errors)
	}
}

func TestAnUnclosedBlockStillReadsTheImportsAfterIt(t *testing.T) {
	file := Parse("<?php if ($x) {\nuse A;\nclass B { }\n", token.Latest)
	block := file.Stmts[0].(*ast.If).Then.(*ast.Block)
	if got := stmtTypes(block.Stmts); got != stmtTypes([]ast.Stmt{&ast.Use{}, &ast.ClassDecl{}}) {
		t.Errorf("the block has %s", got)
	}
}
