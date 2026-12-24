# ADR 0250: A closed loop is run on the IR after the decision

Status: Accepted (hamza, 2026-12-18: "I agree", on [evalbuf](../../gauntlet/results/evalbuf-2026-12-18.md)'s recommendation, after
[staticbuf-2026-12-08](../../gauntlet/results/staticbuf-2026-12-08.md)). Extends [ADR 0217](0217-a-loop-whose-state-stays-static-is-run-by-staging.md)
to loops over storage; placed by [ADR 0210](0210-legality-is-decided-before-a-representation-is-chosen.md).

## Context

ADR 0217 runs a loop whose state stays static while staging, and a buffer is storage from its declaration, so a loop over a table
the program makes was always code: CRC-32's table filled at run time, a JSON text the program knows parsed at run time. Holding a
buffer of known contents as a value while staging was built twice and reverted twice: every rule of the memory model (P3, the
lends, the release at a table's death, reuse, noalias) expects storage, and each had to be stated again for a value that has
none, seven hooks and counting, and one crash where a host wrote the program's constant data.

## Decision

1. **A loop is closed** where its initial values and every value its body reads from outside it are computed from constants
   alone, by operations the IR's interpreter runs (`ir/run.go`): arithmetic, comparisons, tables and buffers (`new`, `set`,
   `index`, `len`, `freeze`, `array`, a global of constants), `if`, `loop`, `tabulate`. A call, a cell, a map is no part of one.
2. **After the decision, before ρ** (`represent`'s head, ADR 0210): a closed loop is run by the interpreter, the same one the
   analyses are tested against, within its step budget. The memory model's rules are the program's as written, decided before;
   the run changes how a value is computed.
3. **The run is its own proof** (ADR 0217 item 2): a loop it ran is counted proven to end, its operations computed exactly in ℤ
   and no target's, so not counted (item 5); an obligation a later decision would have owed of them is owed of nothing. kara's
   core on Go, refused because the decision could not bound a limb's multiply-accumulate, is computed and accepted, every value it
   leaves inside the word.
4. **Its results take their values where nothing is lost**: an integer inside the target's word a constant, a Boolean a
   constant; a table whose every reader is a `freeze`, each freeze an `array` of constants inside the word, the program's
   constant data (ADR 0209), which no store and no host can write, a frozen table being a value. A result of any other kind or
   reader, or a run that does not end within the budget or meets what the interpreter does not run, leaves the loop as code.
5. **The loop is then gone**, and what only it read (the `new` it began with) is pruned.
6. **Soundness** is ADR 0009's: the interpreter is the IR's meaning, so the run's results are the values the program computes,
   and a closed term computes the same value at every run.

7. **A buffer a host writes is not closed** (2026-12-24, [closedwritten](../../gauntlet/results/closedwritten-2026-12-24.md)): the call hands back the same storage under the same name, so what is read of it after is the host's.

## Why not

- **A buffer of known contents as the evaluator's value** (2026-12-08, 2026-12-18): a representation chosen while staging, where
  every rule of the memory model expects storage; each rule stated a second time, and a host given constant data wrote it.
- **Scalar replacement of aggregates alone** (SROA, LLVM's `sroa`): it needs every access at a constant offset, and CRC-32's table
  is stored at the loop's counter; it is what a run leaves where the loop is unrolled, not the run.
- **A table result with another reader made constant data**: a store into it, or a host lent it, would write the program's
  constant data, 2026-12-08's crash; such a loop stays code until a reader of a table is shown to read only.
- **Numerals past the word as results**: a table of them as constants costs K(ℕ*) each built by the rung (47 s for 451 on
  windows, evalbuf); left as code until that is cheaper.
- **A second interpreter for the compiler**: two meanings of the IR, one tested against the analyses and one trusted by the
  compiler; the one interpreter moved out of the tests instead.
