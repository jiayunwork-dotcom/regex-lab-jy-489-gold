# regex-lab

A small CLI for exploring how regular expressions are parsed. The pattern is
tokenized and parsed into an AST by a hand-written tokenizer and
recursive-descent parser (`internal/reparse`), rendered as a human-readable
explanation (`internal/explain`), and executed against sample lines using the
standard library `regexp` package for guaranteed-correct matching semantics
(`internal/match`).

## Build

```
go build -o regex-lab .
```

## Usage

```
regex-lab explain '^(\w+)@([\d.]+)$'
regex-lab tokens  'a|b*'
regex-lab test    'error|warn' -file example/lines.txt
```

- `explain <pattern>` prints one human-readable line per AST node.
- `tokens <pattern>` prints the token stream with byte positions.
- `test <pattern> -file <path>` validates and compiles the pattern, then
  matches every line of the file and prints a summary such as
  `2/10 lines matched` with a per-line check mark or cross.

Exit codes: `0` on success, `1` on a bad pattern or file error, `2` on a
missing or unknown subcommand.

## Supported syntax

Literals, `.`, character classes (`[a-z0-9_]`, negation with `^`,
shorthands `\d` `\w` `\s`), quantifiers `* + ?`, alternation `|`, capture
groups `(...)`, and the anchors `^` and `$`.

## Tests

```
go test ./...
```
