# A function -checked traps is the double word's theory on Go, its trap held (2026-12-02)

[assessment-2026-12-02c](../../docs/assessment-2026-12-02c.md) §5 item 1(a): the first of the three shapes that kept the Go printer's
code for the double word.

## What was built

The expansion took only a function its decision proved whole. A `-checked` build whose decision traps one of its operations kept
the printer's E code whole. Held (ADR 0210) records the decision's verdict, and under `-checked` the verdict can be a trap:
- **A Held operation in mode `trap`** is counted trapped and keeps its trap; a proven one is counted proven, as before.
- **The expansion takes a function its decision accepted**: each operation proven, trapped, or closed on the word (Lemma C). A
  closed one is decided again, by its operands, which the expansion does not change.
- **The theory's own statements must each be proven** where they are inlined: none of the term's may be counted at all, whether
  unproven, trapped or closed (`Legality.TermCounted`). Before, "every count proven" read the program's traps as the theory's
  failure.

`go.wadd((a + b) / 2 + a, 1)` under `-checked` on Go is now the theory's digits for the midpoint, with the program's sum still
trapped (`panic("int overflow")`).

## What failed first

Nothing failed. The rule was ADR 0210's, extended to a trap.

## Paid and bought

- **Compile time, run time, code size**: not measured. No program in the corpus is built `-checked` with E.
- **Proofs**: unchanged.
- **Refusals**: none changed.
- **Emitted text changed**: none in the corpus.
- **Compiler lines**: `ir/decide.go` (the trap in Held, `TermCounted`), `ir/expanddouble.go` (the gate, `provenAt`),
  `ir/pipeline.go`.
- **Planted faults**: `PlantHeldTrapProven` (a Held trap read as a proof, the trap lost), witnessed by
  `TestBlochsMidpointIsProven`. It replaces `PlantExpandUnproven`, whose gate is gone.

## Not built

The other two shapes:
- **An `if` whose value is in E** is refused on every target before any printer sees it, so it does not keep the Go printer's code.
  It is a correct program refused: the double word's selection carries a loop's joins (ADR 0153) and not an `if`'s, though r
  commutes with a choice as with a loop. `x = if k == 0 { a + b } else { a - b }; x / 2` over full words is refused on Go, the
  JVM and windows. Owed, on every printer.
- **A division by a run-time word** keeps the Go printer's `bits.Div64(h, l, w)`. Its precondition h < w is the decision's proof
  that the quotient is a word: q < 2⁶⁴ ⇔ x < 2⁶⁴·w ⇔ h < w. Written in the theory, `((h << 64) | l) / w` cannot be decided alone,
  its relation's coefficient 2⁶⁴ being past what the logic reads (ADR 0179). A note first.
