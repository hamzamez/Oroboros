# 0212 — A normal form is the evaluator's residual, read back in J

Date: 2026-12-05
Status: Accepted; built ([normalform-2026-12-05](../../gauntlet/results/normalform-2026-12-05.md)), the reducer's deletion next

## Context

Step 5(e2) of the rewrite (rewrite-research.md §6) ends with the old reducer deleted, about 10,700 lines of `core/`. Its last
reader is `cmd/oro`, which prints a program's normal form against a target: each exported definition, an unapplied `fn`,
reduced by β and δ until only the target's primitives are left, then printed in J (`core.ShowTerm`). The book shows that output
in 145 blocks (chapters 00–13, 137 of them on the `tutorial` target): `area = fn(u, v) { u * v }`, and, in chapter 6,
`t = f(1); t - t` against `f(1) - f(1)`, which teaches ADR 0071 (work stays where it was written).

Since 2026-12-05 the evaluator is the compiler (step 5(d)), so these blocks show a reduction that no longer compiles anything.
hamza (2026-12-05), after the three options were laid out with what each buys and costs: "let's go with option 1".

## Decision

1. **The normal form is the evaluator's.** `cmd/oro` stages each exported definition by the evaluator (ADR 0203: staging is
   evaluation), its parameters unknowns whose sorts the evaluator infers from their uses, as it does for any definition, and
   stops at IR_A: no decision, no representation, nothing compiled. A target still decides where evaluation stops (ADR 0002):
   what it declares primitive is left as a call.
2. **Read back in J.** The residual is reified into a core term and printed by `core.ShowTerm`, the one printer of J: a
   region's values a block's bindings, `branch` and `if` an `if`, a `loop` a `loop` with `again`, a primitive's call its
   application (an operator infix). This is normalization by evaluation (Berger and Schwichtenberg 1991): evaluation into
   values with the parameters reflected as unknowns, then reification; the evaluator's `lift` is already reify (eval.md §1),
   and reading the IR back is the reader's inverse on the IR's image.
3. **A value is bound where the residual needs it.** A value used once is printed at its use where moving it reorders no
   effect; a value used twice, or an effect a later effect follows, is bound in the order it was made; a pure value nothing
   uses is gone, and an effect nothing uses stays. This is ADR 0071 read backwards: the residual keeps every evaluation where
   it was written (no CSE, no hoisting), so `t = f(1); t - t` and `f(1) - f(1)` stay apart.
4. **The old reducer is deleted** once `cmd/oro` and the six other readers of it (`ir/keep.go`, `realize.go`, `callback.go`,
   `claimconst.go`, `emit/doublefunc.go`, `limbfunc.go`) are moved; the book's 145 blocks are regenerated, and the book session
   is told what changed.

## Why not

- **Keep the old reducer for `cmd/oro` alone.** No work now and no book change, but the 10,700 lines would stay, every language
  change made twice or the two drifting, so that a construct the compiler accepts fails or lies in a block. Two meanings of
  "normal form" would live on, and the book would teach the one that is not the compiler's, a stale document by design. The
  124 planted faults of `core` that no witness reaches would stay owed on a path that compiles nothing, and step 5's exit,
  "the old compiler deleted", would not be met.
- **Retire `oro`, and the book shows `gen` or `ir`.** The least compiler work, and one truth too. But chapters 2–5 teach
  definitions, modules and choice by what a program becomes in the language's own notation; `gen` shows a host's code and `ir`
  a notation those chapters have not introduced, against the book's rule that a chapter uses only what came before. The book
  session would rewrite 145 blocks and the prose around them, more than (2)'s regeneration asks.
- **Print the IR's text under `oro`.** The IR is the printers' input (ADR 0038), not a notation the reader writes; a normal
  form is a term of the language.

## Consequences

- One printer, IR_A → J, to build and to check: the 145 blocks are its test, and each block's change is named before it is
  accepted.
- A residual's binder names are the program's where the evaluator kept them (`e.names`), and fresh otherwise; a block whose
  prose names a binder of the old output is the book session's to read again.
- Chapter 6's lessons stand if (3) holds of the residual; where a block's shape changes, the change is the evaluator's meaning,
  and the prose follows it.
- The same printer can show a term a refusal quotes in J, reduced (the owed half of finding 110).
