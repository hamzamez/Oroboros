# A table of constants is static data (2026-12-02)

assessment-2026-12-02b §5 item 1; the note [consttables-research](../../docs/consttables-research.md), the decision ADR 0209.

## What was built

The evaluator makes each column of integer constants (each within ±(2⁵³ − 1)) a read of a global, `(global NAME (array c…))`,
named by its integers, where it made an `array` of constants. The IR's text carries the literal with the read (printed and read
back); the verifier takes a read with its literal as declared. Its facts are the literal's in every place that read an `array` of
constants: the interval analysis (its length and element hull), the content facts (a read is one of its entries, `ir/content.go`),
the strings' predicates (its bytes valid UTF-8, `ir/strpred.go`), and the evaluator's static sizes (`sizes`). Each printer writes
the global once at module level from a registry keyed by its text, beside the constants of ℤ (`emit/host.go`): Go a package-level
slice, the JVM a `private static final` array (an element written by its representation's form), JavaScript a module `const` (a
typed array's `of` where the table's elements are one), LLVM a `private unnamed_addr constant { i64, [n x iW] }`, its length then
its elements at their width, read signed.

## What failed first

- The gate lost seven proofs on the first run (the book's `claims/max.oro`, `bsearch`, `merge`, `pmax`, `text/back` and `bytes`,
  and the examples'): an `array` of constants had been known in three more places than the interval analysis, which a global was
  not: the evaluator's static length (`sizes`), the content facts, and the strings' predicates. Each now reads the literal.
- `cmd/plants` was not run after a planted fault was added, and `TestEveryPlantIsRegistered` failed: the rule the memory states.
- A heredoc ate `\n` in two Go string literals once more.
- The test first counted every `array` and found one: the argument list Go's `fmt.Println` takes, a table of `go.Value`s, no table
  of constants. It counts tables of integers.

## What was measured

| `trp.exe` by the evaluator | bytes |
|---|---|
| getput-2026-12-02 | 36,352 |
| tables of constants as static data | **34,816** |

The eval gate's verdicts the same on four targets; the old compiler's emission byte-identical (it makes no global).

## Paid and bought

- **Size**: `trp.exe` 36,352 → 34,816 bytes; `evalsize.txt`'s bound lowered.
- **Run time**: per table per run, one allocation, n stores and one release fewer on windows, one allocation on the hosts; not
  measured on the gauntlet yet.
- **Proofs**: unchanged (the facts are the literal's wherever the `array`'s were).
- **Code**: the IR about 60 lines, the four printers about 70, the evaluator about 40; three tests and two programs.

## Not built

- A table of strings on LLVM (`@.str.N` pointers are constants too), an element of ℤ, a record's columns of mixed sorts: when a
  measurement asks.
- The old compiler making globals: it ships until step 5, and its emission is the baseline.
