# Tusk PHP parser

A lossless PHP lexer and a fault-tolerant PHP parser in Go, used by the
[Tusk PHP language server](https://github.com/Tusk-PHP/lsp).

- The lexer gives the same tokens as PHP's `token_get_all`, and the parser
  follows PHP's own grammar, for PHP 7.4 and 8.0 to 8.6, version by version.
  `short_open_tag` is off, so `<?` is inline HTML.
- Every byte of the source belongs to a token, so source text can be rebuilt
  from them exactly.
- Broken or half-typed code still parses: the parser recovers, reports each
  syntax error with its span, and keeps the rest of the tree.
- No dependencies outside Go's standard library.

For every supported PHP version, CI checks over the sources of Laravel and
Symfony that the lexer gives the tokens `token_get_all` gives and that the
parser rejects the same files PHP's own parser rejects. It also compares
operator trees with nikic/php-parser.

```sh
go get github.com/Tusk-PHP/parser
```

## Packages

| Package | What it holds |
| --- | --- |
| `token` | Token kinds, PHP versions (`token.PHP74` to `token.Latest`) and ASCII case folding for PHP names (`FoldName`, `EqualFold`) |
| `lexer` | `lexer.Lex` turns a file into tokens; `lexer.LexCode` starts inside `<?php`; `AppendLex` reuses a caller's buffer |
| `ast` | The syntax tree: node types, byte-offset spans, `ast.Walk`, `ast.Children` and line helpers |
| `parser` | `parser.Parse` and `parser.ParseCode` build an `*ast.File`, with its syntax errors, from source |

```go
src := "<?php\nclass Invoice {}\nclass Order extends {}\n"
file := parser.Parse(src, token.PHP84)
for _, e := range file.Errors {
	fmt.Println(e.Start, e.Message) // 43 syntax error, unexpected '{', expected a name
}
ast.Walk(file, func(n ast.Node) bool {
	if c, ok := n.(*ast.ClassDecl); ok {
		fmt.Println(c.Name.Text(src)) // Invoice, then Order
	}
	return true
})
```

Positions are byte offsets into the source.

## Versions

The API may still change before 1.0. Breaking changes are called out in each
release's notes.

## Development

```sh
go test ./...
```

The corpus tests and benchmarks need the Laravel and Symfony fixtures:

```sh
composer install --working-dir testdata/laravel --no-scripts
composer install --working-dir testdata/symfony --no-scripts
```

The comparisons with PHP run for each command in `TUSK_PHP_TOKENIZERS`,
separated by `;`, and are skipped when none is set outside CI:

```sh
TUSK_PHP_TOKENIZERS='php;docker run --rm -i -v /tmp:/tmp:ro php:7.4-cli php' go test ./lexer ./parser
```

`TUSK_STRICT=1` makes the parser panic instead of recovering from an internal
error, for development. See [AGENTS.md](AGENTS.md) for the rules changes follow.

## Issues

Bugs and feature requests are tracked in
[Tusk-PHP/lsp](https://github.com/Tusk-PHP/lsp/issues) with the
`area: parser` label. Pull requests go here.

## License

MIT
