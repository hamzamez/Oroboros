# The Go printer's laws completed: a shift by zero, and a closed value in an arm (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 2, from the book session's B11 observations on the readonce
listings (exchange, 2026-12-03).

## The algebra

- **A shift by zero is the identity.** A shift is the action of (ℕ, +) on a word, x ↦ x·2ᵏ and x ↦ ⌊x/2ᵏ⌋, and the action of 0
  is the identity: x·2⁰ = x = ⌊x/2⁰⌋. This holds for the IR's shifts and for U's calls `u64<<` and `u64>>`. The double word's
  read-back of a high digit by 0 printed `(v17 >> 0)` in chapter 13's wide sum, and `(v9 >> 0)` in chapter 14's.
- **A closed value is a constant wherever it is read.** The printer folds a closed value into its literal (readonce's rule 2),
  but `plan.ExprOf`, which spells an arm as an expression for `&&` and `||`, built the arm from its statements' definitions and
  never asked. Chapter 7's `near_half` printed `(45 <= v0) && (v0 <= (50 + 5))`. A `Folder` speller now reports its folded
  values, and `ExprOf` reads them as the constants they are.
- **B11's third observation is no printer law.** The high word's `uint64 → int → + → uint64` each trip is the words' choice of
  row for a residue, by supply alone, where the row of a value computed modulo 2⁶⁴ is free. A choice by a minimum cut over the
  conversions, as the JVM's `int`/`long` already is, would remove it. It is item 5′ of the plan.

## The judgement, without a clock

Go's machine code for each changed file, its baseline text against its new one (`go build -gcflags=-S`, addresses, source
positions and the GC bookkeeping dropped):

| file | machine code |
|---|---|
| `examples/u128/factorials.oro` | the same, 501 lines |
| `gauntlet/differential/cases/double-word.oro` | the same, 260 lines |
| `lib/num/u128.oro` | the same, 243 lines |
| `gauntlet/differential/cases/bits-edges.oro` | the same multiset of 221 instructions (19 multiplies), registers renamed, one spill and a remainder's sequence scheduled in another order; the function 1,043 bytes against 1,042 |

Go's compiler is not canonical over `x >> 0`. `(v22 >> 0) % c` and `v22 % c` lower the remainder by the constant into the same
instructions, in another order. bits-edges is a differential case and no benchmark covers it. The three files a benchmark could
touch compile to exactly the code they did. The book's chapters 7, 13 and 14 change one line each, all three on Go.

## What failed first

- The comparison tool's first filter for Go's hex dump also matched the instruction lines, so it compared the functions' headers
  alone and called three files the same. Printing how many lines it read showed it; anchored to a whole line of hex pairs, it
  reads 243–501 lines a file. Its verdicts are the second run's.

## Paid and bought

- **Emitted text changed**: four Go files, accepted with the table above. Chapters 7, 13 and 14 one Go line each, and chapter 7's
  "the Go shows it was computed: 50" now reads "45 and 55 are 50 ∓ 5" (exchange L27).
- **Run time**: the same machine code in three files; the same instructions reordered in the fourth. No clock.
- **Compile time, proofs, refusals**: unchanged; the printer reads IR_P.
- **Compiler lines**: `ir/golang/golang.go` +25, `ir/plan/plan.go` +12; two planted faults, `PlantShiftByZeroKept` and
  `PlantFoldedArmExpanded`, witnessed by `TestAPrintersLawsAreItsAlgebras`.

## Not built

- The words' row of a residue by a minimum cut (item 5′).
- The JVM's and JavaScript's printers: neither printed these forms in the book; their own folding is theirs, unmeasured here.
