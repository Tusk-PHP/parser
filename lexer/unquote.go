package lexer

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

var doubleQuotedEscapes = map[byte]byte{'\\': '\\', '"': '"', '$': '$', 'n': '\n', 't': '\t', 'r': '\r', 'v': '\v', 'f': '\f', 'e': 0x1b}

// Unquote returns the value of a quoted string literal, and false for one that
// interpolates or that PHP refuses.
func Unquote(lit string) (string, bool) {
	if len(lit) < 2 || (lit[0] != '\'' && lit[0] != '"') || lit[len(lit)-1] != lit[0] {
		return "", false
	}
	body := lit[1 : len(lit)-1]
	if lit[0] == '\'' {
		return singleQuotedValue(body), true
	}
	var out strings.Builder
	out.Grow(len(body))
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c == '$' {
			return "", false
		}
		if c != '\\' || i+1 == len(body) {
			out.WriteByte(c)
			continue
		}
		next := body[i+1]
		if decoded, ok := doubleQuotedEscapes[next]; ok {
			out.WriteByte(decoded)
			i++
			continue
		}
		n, width, valid := escapedNumber(body[i+1:])
		if !valid {
			return "", false
		}
		if width > 0 {
			out.WriteString(n)
			i += width
			continue
		}
		out.WriteByte(c)
	}
	return out.String(), true
}

func singleQuotedValue(body string) string {
	if !strings.Contains(body, `\`) {
		return body
	}
	var out strings.Builder
	out.Grow(len(body))
	for i := 0; i < len(body); i++ {
		if body[i] == '\\' && i+1 < len(body) && (body[i+1] == '\\' || body[i+1] == '\'') {
			i++
		}
		out.WriteByte(body[i])
	}
	return out.String()
}

// escapedNumber decodes the numeric escape s starts with, after its backslash.
// A width of 0 means there is none; valid is false for a \u{...} PHP refuses.
func escapedNumber(s string) (value string, width int, valid bool) {
	switch {
	case s[0] >= '0' && s[0] <= '7':
		end := 1
		for end < len(s) && end < 3 && s[end] >= '0' && s[end] <= '7' {
			end++
		}
		v, _ := strconv.ParseUint(s[:end], 8, 16)
		return string([]byte{byte(v)}), end, true
	case s[0] == 'x' && len(s) > 1 && isHexDigit(s[1]):
		end := 2
		if end < len(s) && isHexDigit(s[end]) {
			end++
		}
		v, _ := strconv.ParseUint(s[1:end], 16, 8)
		return string([]byte{byte(v)}), end, true
	case s[0] == 'u' && len(s) > 1 && s[1] == '{':
		r, width, tooLarge := codepoint(s)
		if width == 0 || tooLarge {
			return "", 0, false
		}
		return encodeCodepoint(r), width, true
	}
	return "", 0, true
}

// codepoint reads s, which starts with u{, up to its }. The width is 0 when
// what is between them isn't a hexadecimal number.
func codepoint(s string) (r rune, width int, tooLarge bool) {
	end := strings.IndexByte(s, '}')
	if end < 0 {
		return 0, 0, false
	}
	v, err := strconv.ParseUint(s[2:end], 16, 32)
	switch {
	case errors.Is(err, strconv.ErrRange), err == nil && v > unicode.MaxRune:
		return 0, end + 1, true
	case err != nil:
		return 0, 0, false
	}
	return rune(v), end + 1, false
}

// encodeCodepoint writes r as PHP does: a surrogate gets its own three bytes,
// where Go's conversion would replace it with U+FFFD.
func encodeCodepoint(r rune) string {
	if !utf16.IsSurrogate(r) {
		return string(r)
	}
	return string([]byte{0xE0 | byte(r>>12), 0x80 | byte(r>>6)&0x3F, 0x80 | byte(r)&0x3F})
}

// InvalidCodepoint finds the first \u{...} that PHP refuses in text, the
// contents of a string that isn't single-quoted: its bytes, and whether its
// number is too large rather than malformed. at is -1 when there is none.
func InvalidCodepoint(text string) (at, end int, tooLarge bool) {
	if !strings.Contains(text, `\u{`) {
		return -1, -1, false
	}
	for i := 0; i+1 < len(text); i++ {
		if text[i] != '\\' {
			continue
		}
		if !strings.HasPrefix(text[i:], `\u{`) {
			i++
			continue
		}
		_, width, tooLarge := codepoint(text[i+1:])
		switch {
		case tooLarge:
			return i, i + 1 + width, true
		case width == 0:
			end := i + len(`\u{`)
			if closing := strings.IndexByte(text[i:], '}'); closing >= 0 {
				end = i + closing + 1
			}
			return i, end, false
		}
		i += width
	}
	return -1, -1, false
}

// InvalidOctalDigit returns the place of the first 8 or 9 in a number whose
// leading zero makes it octal, which PHP refuses, or -1.
func InvalidOctalDigit(number string) int {
	if len(number) < 2 || number[0] != '0' {
		return -1
	}
	invalid := -1
	for i := 1; i < len(number); i++ {
		switch c := number[i]; {
		case c == '_' || isOctalDigit(c):
		case c == '8' || c == '9':
			if invalid < 0 {
				invalid = i
			}
		default:
			return -1
		}
	}
	return invalid
}
