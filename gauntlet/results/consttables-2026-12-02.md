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

**Where a global is read, and the outliner.** The windows gauntlet through the evaluator, measured after (its harness checking all
22 cases against Go's answers first): the JSON tree **1.18×** the old compiler's, where it was 1.10 before getput. Bisected in a
worktree to 6b01d4bd (tables made in front of the loop); static data changed nothing (with or without it 1.18), the `fill` flag
nothing (the file byte-identical). With every block spliced back both placements ran alike, so it was the outlining: a table read
inside a block is a constant of that block's text, and `parse`, whose four calls read four documents, was four functions (50 in
the file against 40). A global read is a constant, so the outliner's anti-unification now takes it as one, lifting it to a
parameter where a class of blocks disagrees on it (`blockConst`): `parse` two functions, the file 40, **the tree 1.10× again**, and
`trp.exe` 34,816 still (made at the function's top instead, the tree was 1.10 and `trp.exe` 36,864). A static table is read where it
is read, a loop included.

## What was measured

| `trp.exe` by the evaluator | bytes |
|---|---|
| getput-2026-12-02 | 36,352 |
| tables of constants as static data | **34,816** |

The eval gate's verdicts the same on four targets; the old compiler's emission byte-identical (it makes no global).

## Paid and bought

- **Size**: `trp.exe` 36,352 → 34,816 bytes; `evalsize.txt`'s bound lowered.
- **Run time**: per table per run, one allocation, n stores and one release fewer on windows, one allocation on the hosts; the
  JSON tree 1.10× the old compiler's on windows, as before getput (1.18 between).
- **Proofs**: unchanged (the facts are the literal's wherever the `array`'s were).
- **Code**: the IR about 60 lines, the four printers about 70, the evaluator about 40; three tests and two programs.

## The tree's remaining 1.10×, narrowed

With every block spliced back the evaluator's tree is still 1.10× the old compiler's (3,010 ns against 2,740), so the rest is in
the code, not the outlining. `tree_measure` at the build's `-O2`, the two compilers': 2,791 lines of assembly against 2,281, 355
jumps against 298, 72 calls against 64, and **15 stack references against 21** (rewrite12 had 54 against 21: the stack is no
longer the difference). Same allocations per run (8 release sites against 3, on more paths, one run each). So it is more branching
code on the parser's path; which branches are hot needs a profile. Owed before step 5, as before.

## Not built

- A table of strings on LLVM (`@.str.N` pointers are constants too), an element of ℤ, a record's columns of mixed sorts: when a
  measurement asks.
- The old compiler making globals: it ships until step 5, and its emission is the baseline.
