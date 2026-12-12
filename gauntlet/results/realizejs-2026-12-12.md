# The browser states its realizations (plan item 5, step 2), 2026-12-12

[realize-research](../../docs/realize-research.md) §3, [ADR 0225](../../docs/decisions/0225-a-realization-holds-where-its-result-is-in-its-codomain.md).
`targets/js/realize.oro` states 55 names, `!=` among them, and the browser's layer glues it. **No operation of the language is found by
spelling on Go, the browser or the LLVM family**; the plain JVM keeps the search until it is archived. Four things are still read off a
declaration's name on every target, and are plan item 6's: a fused operation's form (`mul_wrap`), a word's rendering
(`decimal_word`), the shift and mask of a quotient by 2^k, and a sort's equality (`eq_string`).

## What it needed

The LLVM family's later realizations are restrictions of an operation's **domain**, chosen where the operands are proven in it.
JavaScript's `&` is another thing: ToInt32 of the and, the operation followed by a reduction into S₃₂, so it is the and exactly where
the **result** is proven there. Read by spelling, JavaScript had a second rule for it. One rule says both: q : A → R realizes the
operation where the operands lie in A and the result in R, the second half a theorem for an exact operation. With it the second rule,
its field on the target and the IR text's second way to write a choice are deleted.

The first realization now holds on the whole word, the split by 2³² (`js.and_s53`), where the search's first was the 32-bit operator,
wrong past it and refused where no window held.

## What it found

- **The wrong answer of [exprform](exprform-2026-12-12.md)**, on the compiler as it shipped: the comparison under `-checked` differed
  in one compile, an `&` in a conditional's arm printed by the default form.
- **A first realization asked nothing of its operands.** The random terms, run on the statements before they landed, gave a wrong
  answer where the shipped compiler refused for a reason that refuted itself: a constant of 2⁵⁶ − 2²⁴ made by a pass at JavaScript's
  `|` ([randombits](randombits-2026-12-12.md), item 4). The constant's fix is fusion's; and a constant outside the target's words is
  refused at a first realization, on every target (`outsideTheWord`, `PlantOperandPastTheWord`).

## Measured

0 of 1,897 compiles differ: the browser's, windows' and Go's 271 each, plain and under `-checked`, and the browser's on fixed limbs. The
comparison was first seen to fail: `realize < = js.<=` changes 29 of the browser's. `TestTheBrowserStatesItsRealizations` holds each
statement to the search's finding but `&`, `|` and `⊕`, reads the form chosen in each window, and loses the unsigned one with
`PlantResultUnasked`. 265 random terms, the whole differential.

## Paid and bought

| | |
|---|---|
| emitted text, run time, size, proofs, refusals | none on the corpus |
| compiler lines | −140 the second rule, its field and the IR text's second form; +55 the result's condition and the refusal |
| target lines | targets/js/realize.oro, 58 |
| compile time | none measured |
| a rule made less general | none; two rules of choice are one |

## Not built

The search over spellings, `opAlias` and `realizeSpelled`, deleted when the plain JVM is archived.
