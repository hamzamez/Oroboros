# A claim on a rounding was decided before it was an integer

2026-11-29. A wrong answer in the committed compiler, found by the sort ℚ's build: it read the interval analysis
before the numbers are integers, and its tests failed. Ahead of the plan (assessment-2026-11-16 §3.4).

## The defect

```oro
fn tax(cents ∈ 0..10^12) (0..5) { round(Int, cents * 0.08) }
export fn main() { io.print_int(tax(10^10)) }
```

was accepted and printed 800000000. A definition's declared result is a claim decided on its body alone (ADR 0072;
`checkResultClaim`), and the body was lowered and decided *without* the pass that makes its numbers integers
(`SelectNumbers`, ADR 0086). There a rounding is an operation the interval analysis has no rule for, and a value no
rule sets has the zero fact, [0, 0]: a proof from no premise, the lesson CLAUDE.md names. So every claim holding 0
was "established" of a rounding, since the roundings were built (decimals-2026-11-01; read from the code, no older compiler was run). An entry point's own claim
was decided after the pass, and was right; so was every operation's word, index and call. What was wrong is a
*definition's* claim, accepted when false. Its callers were never given the claim as a fact (a definition is inlined,
and a kept one goes through the entry's pipeline), so the printed value is the program's own: the wrong part is the
acceptance.

## The fix

1. **The claim is decided on the numbers as integers**, `SelectNumbers` on a copy of the body first, as `Entry` does.
   Where the pass refuses the body alone (a rounding whose obligation only an instance can meet: `round(0..255, x)`
   with x unclaimed), the claim holds if every value the body yields is a rounding onto a set inside it: a rounding
   is a retraction onto its set, so it is in the set whatever it rounds, and the instance owes that obligation. If
   not, the program is refused, saying why.
2. **An operation with no rule says nothing.** The interval analysis's switch had no default, so a new operation
   was [0, 0] until someone wrote its rule. The default is ⊤ now (a zero, a storage, and any operation to come), and a
   rounding's fact before the pass is its set.

## Witness

`TestAClaimOnARoundingIsDecided`: three false claims refused (a rounding, one under an operation, one past an arm), a
true one, a clamp and a rounding its instance owes accepted, the false instance refused. Planted: the claim decided
before the pass with the rounding's fact unset, and the program above is accepted and prints 800000000.

## Why it was not caught

`numbers_test.go` runs its claims through exported functions, whose claims `Entry` decides after the pass. No test
claimed a set of a rounding in a definition that is not exported, and the interpreter checks facts on functions
after the pass, where no rounding is left. A path nothing runs is a path nothing checks.

## Paid and bought

| | |
|---|---|
| refusals | false claims on a rounding refused; a definition whose rounding is not proven alone and whose claim is not its rounding's set refused where it was accepted |
| emitted text, proofs | unchanged, byte-identical |
| run time | unchanged |
| compile time | one `SelectNumbers` more per claimed definition; not judged |
| compiler lines | `ir/limbs.go` +59, `ir/interval.go` +24 |
| a rule made less general | none |
