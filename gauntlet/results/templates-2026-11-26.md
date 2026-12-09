# templates: a checked form found by spelling is a term; Go's five, and two wrong answers found

2026-11-26. The plan of [assessment-2026-11-26](../../docs/assessment-2026-11-26.md) §5, item 3's
second part, first step ([templates-research.md](../../docs/templates-research.md) §4, steps 1–2 for
Go). Time limit: one working session, met for Go; JavaScript's checked forms owed. Committed split
(hamza, 2026-11-26: "Split, then fix"): the terms and Go's wrong answer here, the decision's wrong
answer found here and fixed next.

## What was built

1. **The mechanism** (`ir/realize.go`'s `realizeSpelled`, `emit`'s `SpelledChecked`): on a target
   that states no realizations, a trapped operation is its spelled declaration's `checked` form, and
   where that form is a definition its instance is inlined as a stated term's is, the same
   ι : Σ_L → T(Σ_H) found rather than stated (ADR 0089). An arithmetic operation's declaration is
   found by spelling, a bit operation's (`<<`) by the language's name. A qualified `checked
   lang.add_exact` names another module's declaration (`core/jreadtarget.go`, `emit/target.go`).
2. **Go's checked forms as terms** (`targets/go/lang.oro`) over Go's own wrapping operations,
   declared as they are (`wadd`, `wsub`, `wmul`, `wdiv`, `wshl`, `wsar`), and the host's panic into ∅
   (`overflow`): `add_exact` by ((s ⊕ a) & (s ⊕ b)) < 0 (Hacker's Delight 2-13), `sub_exact` by ((a ⊕
   b) & (a ⊕ s)) < 0, `mul_exact`, `div_exact` at −2⁶³ / −1, `shl_exact` by the shift back. Five
   closures gone; each operand a value used where it stands.
3. **A term's closed operation is not the program's** (`ir/decide.go`): the decision counted a term's
   own operation where it is not proven, an obligation at the site; one closed on the word (Lemma C,
   in W given the traps), Go's ⊕ and & over a parameter whose fact is ⊤, is no obligation, and was
   counted, `limb-subdiv` 14 of 17 for its 14 of 15 (`TestATermsClosedOperationIsNotTheProgramsTerm`).
4. **Go's `mul_exact` template, a wrong answer, fixed**: it took (−1)·(−2⁶³) for −2⁶³ under
   `-checked`, since `t/a != b` does not see it, Go's −2⁶³ / −1 being −2⁶³ again. The term adds the one
   case, a = −1 ∧ b = −2⁶³. The JVM, JavaScript and windows trapped.

## What was found, and not fixed here

**The decision's reading of `a ∧ (c ∨ y)` failing is unsound** (`ir/interval.go`'s `cond`,
`ir/restrict.go`'s `firstYieldOf`): the rule for `if a { true } else { b }` failing took for the
then-arm's value the first yield of a branch it ended in, so `if a { c ? true : y } else { false }`,
which is a ∧ (c ∨ y), was read as a ∨ b and its failure gave ¬a. A live arm is then read as dead and
its values ⊥. Witness, at 0b11a1b6:

```oro
fn f(m ∈ 0..2, x ∈ 0..255) (Int) {
    v = { var t := array { 0 }
          case { m > 0 && (x < 10 || x > 20) -> { t[0] := 1 }
                 m == 1 -> { t[0] := 1000 }
                 else -> { t[0] := 2 } }
          t[0] }
    v
}
```

f(1, 15) is 1000; windows prints 232 and the JVM −24 (the table typed bytes, the arm that stores 1000
dead), and Go's printed code does not compile ("constant 1000 overflows byte"). Writing `mul_exact`
with a nested `if` met the same misreading through the inlined term (Go printed 129 for 3³²), which is
how it was found; the committed `mul_exact` computes its condition first and does not.

The sound rule (an arm's value is its yield; an arm ending in a branch holds where one arm absorbs, a
`false` for holding, a `true` for failing, or never completes) fixes the witness on four targets, and
it refuses 12 corpus programs whose proofs leaned on the misreading: ten windows programs that read
text, through `lib/os/windows.oro`'s `repair` (its m ≥ 1 arms read as dead, `k + i − s` proven
vacuously), and Go's `os/wc` and `wc-nested`. Their real proofs need the decision to assume a proven
loop invariant (Hoare's rule, the IR's own; repair's 0 ≤ s ≤ i), the next step, with the rule; the
work is kept as a patch beside the check (`.check/soundness-next.patch`).

## What was measured

- `TestACheckedFormIsATerm`: (−1)·(−2⁶³) and (−2⁶³)·(−1) trap on Go, the JVM and windows,
  (−1)·(2⁶³ − 1) does not, 2³²·2³¹ traps and 2²⁶·2²⁶ does not on all four; 3³² on Go. At 0b11a1b6 Go
  printed −9223372036854775808 for the first.
- `TestCheckedStopsOnEveryTarget` passes unchanged (nine cases on four targets), the shift's checked
  form a term since `<<` is found by its language name.

## What failed first

- **A sibling host operation not bound** inside module `go`: a definition's body reaches a sibling
  definition unqualified, not a sibling primitive, and `go.wadd` needs `go` imported, which a module
  cannot be by itself; the terms are a module of their own, `lang`, as LLVM's are, and the
  `checked` name qualified.
- **The overflow's panic declared into `Any`**: its value was assigned after the panic and Go did
  not compile; a function into ∅ (ADR 0090) ends its arm.
- **The nested branch blamed first**: lifting an inlined body's nested tail branch into an `if`
  changed nothing, and the lowerer makes that form itself; a trace of the decision's facts found the
  arm read through its branch, and a program without any term the wrong answer.
- **The count up by four, unproven**: the terms' closed ⊕ and & counted as the program's (item 3).
- **`ir/golang`'s `TestTheMeasuredRules`** printed a trapped add from a partial pipeline with no
  `RealizeOps`, which a checked form that is a term needs; the test runs the interpretation as
  `Entry` does. And the gauntlet's `wordcount-go` file regenerated.
- **The fault's witness proven**: (−1)·2 from a table of small values is proven, so nothing was
  trapped and the fault had nothing to change; the witness takes the word's ends.

## Paid and bought

| | |
|---|---|
| compile time | an inlined term per trapped operation, as windows' |
| run time | the gauntlet's G4 (`wordcount-go` under `-checked`, `gauntlet/go/gen_wordcount_native.go` regenerated), old and new alternating in one window, three runs each twice: `G4WordCountNative` 2.23–2.99 ms against 2.22–2.99, `…Inc` 1.92–2.41 against 2.14–2.44, the same within the noise |
| code size | Go's trapped operations a few statements each, no closure |
| proofs | read off the full check |
| refusals changed | none |
| compiler lines | +99 −3 in `ir`, `emit` and `core` (`git diff --stat`), and a test of 61 (`cmd/build/checkterm_test.go`) |
| language lines | `targets/go/lang.oro` 51; `builtin.oro`'s five templates replaced by seven host operations |
| emitted text changed | Go's `-checked` programs |
| rules made less general | none |
| owed | the decision's misreading (above), next; JavaScript's checked forms; the traps and fits, the derived operations, the coercions, the decode and the recognizer (templates-research §4) |

## What was not built

- **JavaScript's checked forms**: by Lemma S, t = fl(a ∘ b) is in W iff a ∘ b is, and then t =
  a ∘ b, a term over F64's `fadd` and a partial inverse W ← F64 defined where `Number.isSafeInteger`
  holds, a `where` over a host predicate on a double that the decision has no rule for yet.
- The other classes of templates-research §1.
