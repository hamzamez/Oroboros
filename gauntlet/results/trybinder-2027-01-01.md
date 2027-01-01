# A `try` binds what its pattern names

*2027-01-01. From [d3d11](d3d11-2027-01-01.md)'s walls, where it stood as a poor message. It was a right program refused.*

```oro
m = half(n)
try result.'ok(m) = m { … }        // refused: "the pattern is the success constructor, (ok x) …; got (result.'ok #0.0)"
case m { result.'ok(m) -> … }      // accepted
```

A parameter of the name did the same: `fn quarter(m ∈ 0..100) … { try result.'ok(m) = half(m) { … } }`.

**Cause.** A core term holds a pattern as a term, its binder a name and no binding operator, so an enclosing binding of that name closes over the pattern. An arm of a `case` has its binders named apart for that reason (`armApart`, core/desugar.go). `try` and `expect` have patterns too, and were not given it.

**Mend.** They are given it: one call of the same function.

## Also

`TestAnArmOfNumbersWithAPoint` quoted a sentence this batch had changed ([meet](meet-2027-01-01.md)'s: a rounding names a set): its planted fault is refused earlier now, by the name that is no set. The fault was caught, the quotation was old. It was not among the tests chosen for that step, whose list is made from the files a fault's own rule lives in.

## Checked

`TestATrysBinderIsItsOwn`, on Go, the browser and Windows: a name used again by a parameter, a `try` inside a `try`, an `expect`, and a `case`. Its fault, `PlantTryBinderShared`, was seen. Every program of the corpus on each target was compiled before and after, 954 compiles: the same text, and the same words where it is refused.

## Paid and bought

| | |
|---|---|
| bought | a name may be used again by `try` and `expect`, as by every other binder |
| compiler | 4 lines |
| emitted text, refusals | none changed, of 954 compiles |
| compile time | not measured; a walk over each `try`'s pattern and body |
