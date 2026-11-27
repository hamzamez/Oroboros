# jschecked: JavaScript's checked forms are terms, by Lemma S

2026-11-27. The plan of [assessment-2026-11-26](../../docs/assessment-2026-11-26.md) §5, item 3's
second part, [templates-research.md](../../docs/templates-research.md) §4 step 2 for JavaScript:
the five checked templates (`add`, `sub`, `mul`, `not`, `shl` `_exact`), each an immediately applied
closure. Time limit: half a working session, met.

## The algebra

**Lemma S** (the template's own comment, now the term's): for a, b ∈ W = ±(2⁵³ − 1) and ∘ one of
+ − ×, t = fl(a ∘ b) is in W iff a ∘ b is, and then t = a ∘ b. If |a ∘ b| < 2⁵³ the integer is a
double and t is exact; if not, rounding is monotone and 2⁵³ is a double, so |t| ≥ 2⁵³. So

    f_c(a, b) = word(t) where χ_W(t), ⊥ elsewhere,  t = fl(a ∘ b)

a term over the host's own rounded operation (`fadd`, `fsub`, `fmul` over the inclusion `fint`,
each stating its rounding), χ_W on a double (`Number.isSafeInteger`), and its **partial inverse**
W ← F64, the identity on the doubles χ_W holds of: `word_of(t) where js.safe(t)`. The guard
`if js.safe(t)` discharges that `where` by the assumption that is the same term. ~a = −a − 1 is
−a ∈ W, then the subtraction. a·2ᵇ is exact in doubles where finite, so it is in W iff safe, with
a = 0 first, since 0 · 2¹⁰²⁴ is 0 · Infinity, NaN.

## What was built

1. `targets/js/terms.oro`: `lang.add_exact`, `sub_exact`, `mul_exact`, `not_exact` and
   `shl_exact` as above.
2. `targets/js/builtin.oro`: the five templates removed; `+ − ·`, `not` and `shl` name their terms,
   `checked lang.add_exact` and so on; `safe`, `word_of`, `pow2` and `int_overflow` declared as they
   are.
3. `ir/realize.go`: the call rule of fits-2026-11-27 restricted to the IR's own bignum operations
   (`emit.IsBigOp`). A program's direct call of a host operation keeps its own meaning (below).

## What was measured

- `TestCheckedStopsOnEveryTarget`: nine cases on four targets pass, the JavaScript ones trapping by
  the term.
- `TestACheckedFormIsATerm`: 2³²·2³¹ traps and 2²⁶·2²⁶ does not, on JavaScript too. Its planted
  fault, the term left a template, now refuses the program on JavaScript as on Go: neither host
  has a template left.
- The forms, measured in one window, five runs over 2·10⁷ products: the closure 12.02–12.19 ns
  against the term's 11.94–12.11, the same (V8 inlines the closure).
- The emission sweep: the two JavaScript differential cases built with `-checked` changed
  (`shift-div`, `limb-subdiv`). Each closure is now the host's operation, `Number.isSafeInteger`
  and the throw. The proof count rose by two, to 14,276: a trapped operation's result is in W
  wherever it returns (Lemma C), the term's value is ascribed that fact, and the decision taken
  again proves the operation after it (`0 − v7` in `shift-div`).

## What failed first

- **The `where` read as a bare `safe(t)`**, where the guard's assumption is `(js.safe t)`. The
  obligation is discharged by an assumption that is the same term, and two spellings of one name
  are not. The `where` names it qualified.
- **The call rule took a program's `js.+` for a fit**: `wordcount-js` calls the host's own
  operator, `js.+`, and its declaration's checked form is now a term, which the rule of
  fits-2026-11-27 inlined everywhere it stood. That made a counter's increment checked in a
  program built without `-checked`. For `+` the declared form is the operation, correct wherever
  proven, and the checked form is the decision's choice where it traps. For a fit the declared
  form is only the identity. The rule now applies to the IR's own bignum operations alone, and
  `wordcount-js` is byte-identical again.

## Paid and bought

| | |
|---|---|
| compile time | an inlined term per trapped operation under `-checked` |
| run time | the same on V8 (above) |
| code size | a trapped operation three statements and a branch where it was a closure |
| proofs | +2 operations (14,276 of 14,328), the decision after the interpretation |
| refusals changed | none |
| compiler lines | `ir/realize.go` +7 −5, `emit/target.go` +13 (`IsBigOp`); `cmd/build/checkterm_test.go` +9 −4, its fault on two hosts |
| language lines | `targets/js/terms.oro` +38; `builtin.oro` +13 −30 |
| emitted text changed | JavaScript's `-checked` programs: two differential cases |
| rules made less general | the call rule, to the IR's own bignum operations |
| owed | a check the decision after the interpretation proves is still printed (`0 − v7`): a second pass would drop it; the derived operations (`_s53`, `emod`), the coercions, the decode and the recognizer |

## What was not built

- **`and`, `or`, `xor` past 32 bits (`_s53`) as terms**: the split x = h·2³² + l commutes with
  each, digitwise, but the intermediate h·2³² reaches −2⁵³, outside W and exact only as a double.
  And the final W ← F64 is justified by the site's proven result (the narrowest realization the
  facts prove), not by the operands' sets: xor leaves W (x = −2⁵³ + 1, y = 1 gives −2⁵³). A term
  instance decided once under x, y ∈ W cannot discharge it. They stay host operations chosen per
  site, their closure only naming the operands once.
