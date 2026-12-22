# A failure in its set was dropped: 2026-12-22

A failure lost in silence, in main (d164e9ea) and here:

```oro
use result
fn half(n ∈ 0..9) (result.Result(0..9, 0..9)) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }
export fn f(n ∈ 0..9) (Int) {
    r = half(n)
    0
}
```

With `Result(Int, Int)` it was refused, as the book says. With a range it compiled, and nothing was said.

## The cause

A value of a `relevant` variant is used on every path (ADR 0043). Which values are of one was kept beside the evaluator, by the address of a value's first component. Where a header says a range of a payload, the answer is put in its set, which makes the value again, at another address, and of that nothing was known.

It is the third of its kind in four days: what was proven of an operation kept past its fusion (demand), of m / −5 left on m / 5 ([quotfact](quotfact-2026-12-22.md)), and this. **What is known of a value stays with the value**, and so it is kept in the value now (`tup.rel`, eval/value.go). What makes the same value again does it by `with`, which keeps it; a value made otherwise owes nothing. The two maps are deleted.

## Beside it

A loop's invariant was counted as a use by the evaluator, and by 𝒰, which specifies it, was not: `invariant r == r && …` hid the same failure. An invariant is never run. `TestTheEvaluatorsRelevanceIsUsages` found it, on `linkrev.oro`, whose m is of its claims alone.

**Not closed**: a failure put in a `var` and never read, `var r := half(n)`, or written over, is dropped in silence, whatever its set. No specification says what a cell owes; it is in [not-built](../../docs/decisions/not-built.md).

## Witnesses

`TestAFailureInItsSetIsStillOwed`, eight that are refused and three that are not, with `PlantRelevanceLeftBehind` and `PlantInvariantUses`.

## Paid and bought

| | |
|---|---|
| bought | a failure dropped is refused whatever set its payload is said to be in |
| the corpus | byte-identical, and no program of it is refused: none drops one |
| refusals changed | more, of programs that dropped a failure |
| compiler | about the lines it had: two maps gone, a field and a function come |
| language | nothing new: what the book says is so |
