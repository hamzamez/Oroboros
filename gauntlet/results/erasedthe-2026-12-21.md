# An erased ascription keeps its range, 2026-12-21

The second finding of the module rename's plain check: `TestWhatIsAskedIsAnswered`, seed 387707296774. Windows refused a correct
program ("IR_P does not verify: W5"). The browser's refusal in the same log is the known gap the test only logs: f22, a loop starting at
a² past JavaScript's word, with no row for it (not-built.md). No wrong answer.

## What failed

Reduced to six lines (the test's program below). `x4 = loop s = (x2 << 17), i = 0 { … again((a * s) & (a * i), i + 1) }`, x2 up to
2⁵⁰, so s is up to 2⁶⁷. The double word holds s (`SelectDouble`, its type `int 0 2⁶⁷`). The demand (ADR 0257) holds the back edge as
residues: `(a·s) & (a·i)` computed with `wrap`, and ascribed its proven range, 0..3,377,699,720,527,869. The ascription is a word,
so the join takes it. In IR_P every ascription is erased, renamed to its operand. The operand, a `wrap` result, is typed as the whole
signed word, which is not contained in 0..2⁶⁷, so W5 refused the flow.

## The fix

`the(R, x)` is x with a proof that x ∈ R. Where it stands in x's own region, nothing between x's definition and it narrows x: a region
is straight-line, its πs at its head. So x ∈ R wherever x is, and the final erasure meets x's type with R (`eraseThe`, `ir/final.go`).

Two narrower forms were wrong first, each shown by the IR's judge:
- **Everywhere**: an ascription in an arm, after a test, holds only there.
- **In x's region, x a choice's result**: the judge reads a choice's range off its arms, a dead arm's sentinel (−2⁶³, 0) among them,
  and what the ascription knows is which arm is taken. 21 ranges denied (hailstone, words, stein, generic-win …).

So the meet is taken where x is an operation's result.

## Paid and bought

- **Compiler**: about 35 lines of `ir/final.go`; `PlantErasedAscriptionForgets`; `TestAnErasedAscriptionKeepsItsRange`, 1 s, the six
  lines on Go and windows, which sees W5 with the fault.
- **Ranges the judge cannot read off their statements**: 1476 → 1447, the ceiling `mostOwed` lowered to 1447.
- **Emitted text**: 8 windows files, nothing elsewhere. Each change is a range now proven where the text said less:
  - LLVM's `nuw` on adds whose operands are now proven nonnegative: popcount 5, stein 16, mod64 13, wide-seed 17, and the same two
    differential cases.
  - `tail-win`'s `lines` takes `range(0, 17)` where it said `range(0, 2³² + 15)`.
  - `cash`: a function's name, its hash following its type, and its place in sorted order.
- **Proofs, refusals**: unchanged (6932 of 6934, 1576 of 1608).
- **Run time**: not measured. A flag and a range give LLVM more, and no instruction is added.
