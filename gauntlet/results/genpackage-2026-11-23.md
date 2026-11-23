# `gen -package`, and the book checker reads an indented block

Date: 2026-11-23. hamza, 2026-11-23: "yes, add the package flag to gen", on
compiling-chapter-2026-11-23's "Not built".

## What it was

`gen` wrote `package gauntlet` into every Go file, the name of the benchmark package in
`gauntlet/go`, whatever the file was for. A Go project using it had to keep the file in a directory
named `gauntlet`, as the book's §0.5 said.

## What was built

1. **`-package NAME`** (`cmd/gen`): the package the emitted Go file declares. The default stays
   `gauntlet`, so every recorded emission is byte-identical. Two things are refused:
   - a name Go cannot declare, checked by `go/token.IsIdentifier` and not `_`: `1x`, `func`, `_`,
     `a-b`, the empty name;
   - the flag given on a target whose backend is not Go, whose file declares no package. A flag that
     would change nothing is refused rather than ignored, the lesson of "an empty case read as
     everything".

   `TestTheGoPackageIsTheCallers` covers the default, `-package calc`, the five bad names, and the
   flag on js, java and windows.
2. **The book's §0.5**: a checked `gen go … -package calc` block, the module `play/calc`, and the
   refusal on js. The Go host program was run again by hand with the flag, printing 45.
3. **The checker reads an indented fence.** Writing §0.5, the Go example sat in a list item, its
   fences indented two spaces. The checker matched a fence only at the margin, so those blocks were
   neither checked nor counted, though its own comment says an unchecked block "is a count and not
   a silence". It now reads a fence at any indentation, its body's indentation taken off.
   - A planted false core term in an indented block fails, and the true one passes.
   - An indented block with no directive is counted.
   - No chapter had an indented fence (`grep -c '^ \+```'` is 0 in each), so nothing changes in what
     the book checks today.

## What failed first

- §0.5's two new `gen` blocks were written inside a list and passed the chapter's check unchecked:
  the count stayed at 36. That is how the checker's silence was found. The examples were moved to
  the margin, and the chapter now checks 38 blocks.

## Paid and bought

| | |
|---|---|
| compile time, emitted text, proofs | unchanged; the default package is the old literal |
| the book | chapter 0 checks 38 blocks (36 before) |
| compiler lines | `cmd/gen` about 30, its test 45 |
| checker lines | 10 in `docs/book/check.go` |
| a rule made less general | none; a misplaced or malformed `-package` is refused where it was impossible to write before |
