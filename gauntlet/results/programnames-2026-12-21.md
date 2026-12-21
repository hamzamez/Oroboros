# A refusal names the program's function, 2026-12-21

The plan's item 1 ([assessment-2026-12-21](../../docs/assessment-2026-12-21.md) §5).

## What it is

An entry point's unit is named `prefix-local` in the printer's namespace (`gen-main`, `tour-sum-to`, `intervals-main` under `oro
check`), and the IR's functions carry that name into every refusal and note the decision makes. Each command trimmed its own prefix
by hand or not: `check` trimmed `gen-` from lines that began with it, and so printed `intervals-main` and, inside a message,
`intervals-main` again. The map from the program's names to the printer's is injective, so its inverse is taken once, where a
refusal and a note leave `eval.Compile`, a longer name before a shorter (`main2` before `main`); the commands' trimming is gone.

## What it changed

- **Every refusal and note** of the decision, on every command: 479 of the emission step's outputs, no emitted text.
- **The book**: 175 quoted lines in 23 chapters, each `oro:` or `note:` line of a `gen` block, whose programs are built with
  `-name=<folder>`; chapter 0 says that the compiler names a function as the program does. `numbers-third: numbers-third:` became
  `third: third:`.

## What was not built

The double word's refusal still lists its theory's statements, `shr [-inf, +inf] in shr`, where a value it holds as a residue mod
2¹²⁸ is compared, which needs the value: it should name the program's operation, in `feed`'s case `depth >= most` of an unbounded
depth (not-built §8).

## Paid and bought

- **Compiler**: some 40 lines (`eval/compile.go`), 6 removed from `cmd/oro/check.go`; one planted fault, one test.
- **Compile time, run time, proofs**: none.
