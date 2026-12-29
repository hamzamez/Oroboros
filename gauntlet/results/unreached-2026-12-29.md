# A function nobody calls asks nothing of what it calls

2026-12-29. A regression of the batch, found before its merge by compiling raylib's programs as they stand today (82, where the copy kept for this had 17).

```oro
fn real(b ∈ Array(Byte), k ∈ 0..2^62) (r ∈ llvm.float) where k + 4 <= len(b) { … }
pub fn reals(n ∈ 0..2^32-1) (Array(llvm.float)) { …; array { real(b, 4 * i) : i ∈ 0..n - 1 } }
```

A program that used the module and never called `reals` was refused: *"internal: a claim was asked of nobody … the set of its parameter k"*. In main it compiled.

**The cause.** A definition that nothing calls is staged once at the end of a compile, only to see that its values are of the kinds it says (ADR 0204), and that code is thrown away. Since [setgiven](setgiven-2026-12-29.md) a table by a rule is made there, so that its entries' kinds are seen; making it staged a call of `real`, and the ledger wrote that code that runs gives `real` its arguments. Nothing then proved them, for nothing runs.

**The rule** was there already: what is staged and thrown away asked nothing ([claimends](claimends-2026-12-25.md)). This one staging did not take back what it wrote (`Program.Kinds`, eval/define.go).

## Paid and bought

| | |
|---|---|
| compiler | 5 lines |
| emitted text, counts, language | none changed |
| witness | `TestAFunctionNobodyCallsAsksNothing`, its fault `eval.PlantKindsAsked` |
| the check before a merge | compiles raylib's programs from its repository's own commit, not from a copy kept of some of them |
| not covered by the corpus | no module of the library or the corpus holds such a function that a program does not call |
