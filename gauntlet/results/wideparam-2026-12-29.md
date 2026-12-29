# A body given a number past the word compared it by the word's operation

2026-12-29. Wall 37 of the raylib session, cut down to 44 lines by it and the book session: `oro gen -target=go` wrote Go that Go refuses.

```go
func LargeComponent(v0 *big.Int) string {
	if (v0 == 0) {                     // mismatched types *big.Int and untyped int
```

## What it was

An export's `j ∈ Nat` is the host's integer of any size. Whether a function holds such a number was asked of its header, of what it computes and of the tables it is given. A definition's body compiled apart has no header; `component(j)` computes nothing with j and only compares it; and a plain number among what it is given was not asked about. So it kept the word's `==`.

**In the browser it was a wrong answer, and nobody was told.** `v0 === 0` of a BigInt is false whatever it is. Main's text of the same file, run in Node:

| | `name(0n, 5)` |
|---|---|
| before | stops: "four" |
| now | `.x.z.w` |

It takes an export, whose header says `Nat`, that calls a definition compiled apart, which happens from 300 statements **of the IR**, counted with every definition opened: 44 lines are enough where each opens a loop. In a program's own `main` such a number is made by an operation, and that was asked.

## What it is now

- A number given past the word asks for the rung above it (`holdsWide`, `ir/builder.go`); the body is then opened at its calls, as every body that holds one is.
- **The verifier refuses the word's arithmetic or comparison on such a number** (W5, `ir/verify.go`), on the targets whose host has an integer of any size. It would have caught this on both targets: the text was printed because nobody asked.

## Paid and bought

| | |
|---|---|
| compiler | 20 lines in `ir/` |
| refused now that was not | nothing seen |
| emitted text of the corpus | none on Go nor for the browser, of 485 programs |
| witness | `TestABodyGivenANumberPastTheWord`, with `PlantGivenWideUnasked` and `PlantWordsOpOnAnInteger`; either rule alone is enough |
