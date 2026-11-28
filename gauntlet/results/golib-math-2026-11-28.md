# golib-math: math whole, a host's double kept the host's

2026-11-28. The Go library's sixteenth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

`math`, all 97 names: the elementary and special functions, the exact operations, FMA, the bit
maps, the float constants and the integer types' ends.

## Why this is no decision

The language's numbers are ℤ[1/10] with round(F64, ·) their one lossy operation, and F64 has no
NaN and no ∞ (ADR 0086). A double the host computes is IEEE's. The language does not read one as an
element of F64 until it is decoded (numbers.md §6.3, not built), and refuses a comparison or a
computation on it. golib-sort met that refusal, a `Float64()` draw compared.

So math's functions are declared F64 → F64 on finite arguments, their results the host's doubles:
`Sqrt(-1)` is NaN and `Exp(1000)` is +∞, and the program asks `IsNaN` and `IsInf`, the host's own
predicates. The decode, the map from IEEE's doubles into F64 that is partial at NaN and ∞, stays
the decision numbers.md keeps waiting on a trigger.

**The laws a program can state are through integers and those predicates.**
- **Float64bits ∘ Float64frombits = id on U₆₄.**
- **Frexp's exponent and Ilogb**, both integers.
- **Signbit of −0**, true.
- **The rest is printed and compared with Go's output.**

`MaxUint64` is spelled `uint64(math.MaxUint64)`, since the untyped constant overflows an `int`
(golib's crc64 finding).

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `math.oro` 120, generated from the survey's signatures with the algebra, purity and names added |
| programs | `acceptance/math.oro`; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 54 packages, 1,815 names, 1,506 declared, 83.0% |
| owed | the decode of a host's double into F64 (numbers.md §6.3) |
