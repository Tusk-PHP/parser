package lexer

import "testing"

func TestUnquote(t *testing.T) {
	cases := []struct {
		lit  string
		want string
		ok   bool
	}{
		{`'routes/web.php'`, `routes/web.php`, true},
		{`'a\'b\\c\d'`, `a'b\c\d`, true},
		{`"a\"b\\c\nd\$e"`, "a\"b\\c\nd$e", true},
		{`"path/$name.php"`, "", false},
		{`"\x41"`, "A", true},
		{`"\u{41}"`, "A", true},
		{`"\101"`, "A", true},
		{`"\101\x41\x4\u{1F600}\q\u"`, "AA\x04😀\\q\\u", true},
		{`"\400\777"`, "\x00\xff", true},
		{`"\u{D800}\u{DFFF}\u{0000041}\u{10FFFF}"`, "\xed\xa0\x80\xed\xbf\xbfA\U0010FFFF", true},
		{`"\u{110000}"`, "", false},
		{`"\u{FFFFFFFFFFFFFFFFFFFFF}"`, "", false},
		{`"\u{}"`, "", false},
		{`"\u{zz}"`, "", false},
		{`"\u{41"`, "", false},
		{`'\u{zz}'`, `\u{zz}`, true},
		{`"App\Repository\UserRepository"`, `App\Repository\UserRepository`, true},
		{`"trailing\"`, `trailing\`, true},
		{"<<<EOT\nx\nEOT", "", false},
		{`'mismatched"`, "", false},
		{`'`, "", false},
	}
	for _, c := range cases {
		got, ok := Unquote(c.lit)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got %q, %v; want %q, %v", c.lit, got, ok, c.want, c.ok)
		}
	}
}

func TestInvalidCodepoint(t *testing.T) {
	for _, c := range []struct {
		text     string
		want     string
		tooLarge bool
	}{
		{`plain`, "", false},
		{`\u{41}\u{10FFFF}\n\`, "", false},
		{`\\u{zz}`, "", false},
		{`\u{41} \u{zz} \u{}`, `\u{zz}`, false},
		{`\n\u{12`, `\u{`, false},
		{`\u{110000}`, `\u{110000}`, true},
		{`\u{FFFFFFFFFFFFFFFFFFFFF}`, `\u{FFFFFFFFFFFFFFFFFFFFF}`, true},
	} {
		at, end, tooLarge := InvalidCodepoint(c.text)
		got := ""
		if at >= 0 {
			got = c.text[at:end]
		}
		if got != c.want || tooLarge != c.tooLarge {
			t.Errorf("%s: got %q %v, want %q %v", c.text, got, tooLarge, c.want, c.tooLarge)
		}
	}
}

func TestInvalidOctalDigit(t *testing.T) {
	for number, want := range map[string]int{
		"0": -1, "8": -1, "89": -1, "017": -1, "0_17": -1, "0x89": -1, "0b1": -1, "0o17": -1, "08.5": -1, "09e1": -1,
		"089": 1, "0_79": 3, "0189": 2,
	} {
		if got := InvalidOctalDigit(number); got != want {
			t.Errorf("%s: got %d, want %d", number, got, want)
		}
	}
}
