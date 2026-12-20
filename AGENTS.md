# AGENTS.md

Rules for changes to the Tusk PHP parser, for people and agents alike.

## What this is

A lossless lexer and a fault-tolerant parser for PHP 7.4 and 8.0 to 8.6. Its
main user is the [Tusk PHP language server](https://github.com/Tusk-PHP/lsp),
which parses every file of a project and reparses open files as they are typed,
so speed, memory and recovery from broken code matter as much as correctness.

Packages build on each other in this order, and a package imports only from the
ones before it: `token`, `lexer`, `ast`, `parser`. Nothing outside Go's
standard library.

## Correctness

- PHP is the reference. The lexer gives what `token_get_all` gives and the
  parser accepts and rejects what PHP does, for each supported version. When
  they disagree, the fix makes us match PHP, with a test.
- Every byte of the source belongs to a token, and every span points into the
  source.
- The parser must stay fault-tolerant: half-typed code is the normal case in an
  editor. Keep progress guards and partial results on panic; `TUSK_STRICT=1`
  panics instead, for development.
- A new grammar feature records the PHP version that introduced it, and older
  versions report it as a syntax error.

## Performance

- Lexing and parsing are hot paths. Preallocate when the size is known, avoid
  `fmt` and allocations per token, and don't convert between `[]byte` and
  `string` repeatedly.
- A change to lexing or parsing shows `go test -bench . -benchmem` before and
  after on the corpus. A change more than about 10% slower or heavier needs a
  reason.
- Optimize from a profile, not from intuition.

## API

- Everything exported is used by someone. Add exports only when a user needs
  them, and say in the release note when a change breaks existing code.
- PHP names compare with ASCII case folding, as PHP does: `token.FoldName`,
  `token.FoldKey` and `token.EqualFold`, never `strings.ToLower` or
  `strings.EqualFold` (a test checks this).

## Pull requests

Small and focused, one change each, with a release note in the description.
Commits follow Conventional Commits (`fix(parser): ...`, `perf(lexer): ...`).
