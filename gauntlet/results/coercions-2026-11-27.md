# coercions: a host result declared as it is, and the representations that question needs

2026-11-27. The plan of [assessment-2026-11-26](../../docs/assessment-2026-11-26.md) §5, item 3's
second part, [templates-research.md](../../docs/templates-research.md) §4 step 4: the 14 Go
templates of the class "a host result's type coerced". Time limit: an hour, met; most of the class
handed to hamza (below).

## The algebra

A coercion is ρ's representation change (ADR 0083): the host returns an integer in its own type,
and the program holds it in the carrier the set chooses. The value is the same integer, and only
(H, d), the representation and its abstraction function, differ. So where the IR already has the
host's representation the declaration is the host operation **as it is**, and no closure is
needed. Where it has not, the closure is a conversion of a product's components. A call returning
several values cannot be converted component by component in one Go expression, which is why the
closure exists.

| host result | representation the IR has | the 14 |
|---|---|---|
| `uint64` carry in {0, 1} | U (`u64`), the carry's set stated by an `ensure` | `Add64`, `Sub64`: **built** |
| `uint` | none (Go's `uint` is 64 bits here, a type apart from `uint64`) | `Add`, `Sub`, `Mul`, `Div` |
| `uint32` | none (a 32-bit host integer) | `Add32`, `Sub32`, `Mul32`, `Div32` |
| `int64` | none (Go's `int64` is a type apart from `int`) | `strconv.ParseInt`, `binary.Varint`, `binary.ReadVarint` |
| `rune` | none | `strconv.UnquoteChar` |

## What was built

`math/bits`' `Add64` and `Sub64` are declared as the host gives them: `(s ∈ uint64, c ∈ uint64)`
with `ensure c <= 1` (and `b <= 1` for the borrow), `host expr "bits.Add64(…)"`. The carry is held in
the unsigned word as the host holds it, and where an `int` reads it the conversion is the identity
on [0, 1] (`int-of-u64`).

## What was measured

- `TestAcceptanceProgramsRun/math-bits` passes (Add64 and Sub64 chained, printed), and
  `TestHandDeclarationsAgreeWithTheHost` agrees for `go/math/bits`.
- The emission sweep: `lib/num/u128.oro` and `examples/u128/factorials.oro` on Go changed, the
  closure `func(x, y, c uint64) (uint64, int) { … }` replaced by `bits.Add64(…)`, the carry read as
  `int(v97)` where it is compared with 0. Nothing else changed.

## For hamza: a host integer type as a representation

The other twelve need a representation the IR does not have: a host integer type of another
spelling or width (`uint`, `uint32`, `int64`, `rune`) holding a value of a set inside it, its d a
conversion the printer writes at the boundary (`int(x)`), chosen by the declaration. That is the
question already before hamza for LLVM's table elements (i16, i32 beside i8, llvm.md §4's layout):
**is a host's integer type of another width a representation ρ may choose, or only a boundary
type?** Two answers, each algebraic:

- **(a) A boundary type only.** The declaration states each result component's host type, and the
  printer converts it to the carrier at the call (`t1, t2 := strconv.ParseInt(…); v := int(t1)`).
  It is d applied once, and the closure goes.
- **(b) A representation.** The value stays in the host type until a use needs the carrier, as U
  stays `uint64`. That is the general form, and LLVM's narrow elements are its first program.

Until decided, the twelve keep their closures. They are correct, and only opaque to the compiler.

## Paid and bought

| | |
|---|---|
| compile time | none measured; one closure fewer per call |
| run time | none measured: Go inlines the immediately applied closure |
| code size | a call where a closure was, on Go's u128 |
| proofs | unchanged |
| refusals changed | none |
| compiler lines | none |
| language lines | `targets/go/math/bits.oro`: two declarations rewritten, +11 −6 |
| emitted text changed | `lib/num/u128.oro` and `examples/u128/factorials.oro` on Go |
| rules made less general | none |
| owed | the twelve, after hamza's decision; the decode and the recognizer (step 5), measured |
