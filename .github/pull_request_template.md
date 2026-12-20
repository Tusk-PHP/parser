<!-- Mark the PR as a draft while it's a work in progress. -->

## What and why

<!-- What this changes and why. Link the issue it closes: "Closes #123". -->

## Release note

<!-- One or two sentences for users of the release: what changed for them, and whether it breaks their code. Write "None" for tests, refactors and contributor docs. -->

## Checks

- [ ] `go test ./...` passes, with the corpus installed
- [ ] The comparisons with PHP pass (`TUSK_PHP_TOKENIZERS`), if the change touches the lexer or parser
- [ ] New behaviour has a test that fails without it
- [ ] Benchmarks before and after (`go test -bench . -benchmem`), if the change touches lexing or parsing
