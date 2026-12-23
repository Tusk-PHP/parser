package parser

import (
	"strconv"
	"testing"

	"github.com/Tusk-PHP/parser/internal/phpref"
	"github.com/Tusk-PHP/parser/token"
)

const (
	octalMessage    = "invalid digit in an octal literal"
	escapeMessage   = "invalid UTF-8 codepoint escape sequence"
	tooLargeMessage = "UTF-8 codepoint escape is too large"
)

// Literals PHP's lexer refuses, with the bytes the error covers; "" is valid.
var literalCases = []struct{ src, at, message string }{
	{"<?php echo 089;", "8", octalMessage},
	{"<?php echo 0_79;", "9", octalMessage},
	{"<?php echo 0899999999999999999999999999;", "8", octalMessage},
	{"<?php declare(ticks=018);", "8", octalMessage},
	{"<?php echo 0, 00, 017, 0_17, 0x89, 0b1, 890, 08.5, 09e1, 0777777777777777777777777;", "", ""},
	{"<?php echo \"$a[089]\";", "", ""},

	{`<?php "\u{zz}";`, `\u{zz}`, escapeMessage},
	{`<?php "\u{}";`, `\u{}`, escapeMessage},
	{`<?php "\u{ 41}";`, `\u{ 41}`, escapeMessage},
	{`<?php "\u{4_1}";`, `\u{4_1}`, escapeMessage},
	{`<?php "\u{41";`, `\u{`, escapeMessage},
	{`<?php b"\u{zz}";`, `\u{zz}`, escapeMessage},
	{`<?php "\\\u{zz}";`, `\u{zz}`, escapeMessage},
	{`<?php "a $x \u{zz}";`, `\u{zz}`, escapeMessage},
	{`<?php "\u{41 $x}";`, `\u{`, escapeMessage},
	{"<?php `\\u{zz}`;", `\u{zz}`, escapeMessage},
	{"<?php <<<A\n  \\u{zz}\n  A;", `\u{zz}`, escapeMessage},
	{"<?php <<<\"A\"\n\\u{zz}\nA;", `\u{zz}`, escapeMessage},
	{`<?php "\u{110000}";`, `\u{110000}`, tooLargeMessage},
	{`<?php "$a[0]\u{FFFFFFFFFFFFFFFFFFFFF}";`, `\u{FFFFFFFFFFFFFFFFFFFFF}`, tooLargeMessage},
	{`<?php "\u{41}\u{00000000041}\u{10FFFF}\u{D800}\u\U{zz}\\u{zz}";`, "", ""},
	{`<?php "\u{$x}"; '\u{zz}';`, "", ""},
	{"<?php <<<'A'\n\\u{zz}\nA;", "", ""},
}

func TestInvalidLiteralsAreErrors(t *testing.T) {
	for _, c := range literalCases {
		for _, v := range []token.Version{token.PHP74, token.Latest} {
			errs := Parse(c.src, v).Errors
			if c.message == "" {
				if len(errs) != 0 {
					t.Errorf("%q on PHP %s: got %v, want no error", c.src, v, errs)
				}
				continue
			}
			if len(errs) != 1 || errs[0].Message != c.message || errs[0].Text(c.src) != c.at {
				t.Errorf("%q on PHP %s: got %v, want %q at %q", c.src, v, errs, c.message, c.at)
			}
			checkTree(t, c.src, v)
		}
	}
}

func TestInvalidLiteralsAgreeWithPHP(t *testing.T) {
	sources := map[string]string{}
	for i, c := range literalCases {
		sources[strconv.Itoa(i)] = c.src
	}
	for _, php := range phpref.Versions(t) {
		compareWithPHP(t, php, sources)
	}
}
