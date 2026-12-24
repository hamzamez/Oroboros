# A claim about doubles was decided as one about integers

2026-12-24. A wrong answer, in main, on every target, as old as `where` on an `F64`. Found by a worker of the browser: `where 0 <= v && v <= 1` refused a volume of 0.5.

```oro
export fn f(x ∈ F64) (F64) where x < 1 { assert x <= 0; x }     // was proven; 0.5 breaks it
```

The prover's order is ℤ's, where x < 1 is x ≤ 0. Every comparison was read there, whatever its sort. The same through a table's entry, a ∀, a Boolean function, an `ensure`, and `x < n` for an integer n.
The true claims were refused instead: `x < 0.5` gave no `x < 0.75`, a guard gave no `where`, and `x == x` did not follow.

## The set, and why the same procedures decide it

Every element of F64 is a multiple of 2⁻¹⁰⁷⁴. So φ(x) = x·u, with u = 2¹⁰⁷⁴·10⁴⁰, is an integer: φ embeds (F64, +, ≤) in (ℤ, +, ≤), and carries order and sums both ways. A linear claim about doubles is
then a linear claim about integers, which the prover already decides. The 10⁴⁰ puts a numeral of at most forty decimals, such as `0.1`, on the same grid.

| in a claim | on the grid |
|---|---|
| a double | its own integer |
| an integer n beside a double | n·u |
| `0.1`, `1` | 0.1·u, u |
| a sum, a difference, an integer times a double | the same, term by term |
| a product or a quotient of doubles, a numeral on no grid | a proposition of its own text: nothing is known of it |
| a double a host computed | the same: NaN is among its values, so `y == y` does not follow |

A function of the logic that is given doubles keeps its name and loses its equation, since the equation's comparisons were read once, at ℤ. Of a function that counts the entries below 1 nothing is then known;
none in the corpus does this.

A refusal says such a fact in the program's own unit: `known: x < 1`. It gives no `false at:`, since the value there would be a multiple of 2⁻¹⁰⁷⁴ with hundreds of digits.

## Also: a host's `where` on a double

`where 0 <= v && v <= 1` became the range `0..1`, the integers 0 and 1. A double's bounds are now left as the claim they are.

Witnesses: `TestADoubleInAClaim`, twenty-two claims, each false one beside a true one of its shape, with `ir.PlantDoubleReadAsInteger`; `TestADoublesWhere` with `emit.PlantDoubleBoundIsARange`.

## Not built

A host's double as its own type, with its decode (numbers.md §6.3, decided): until then its order cannot be asked at all. A claim's product of doubles.

## Paid and bought

| | |
|---|---|
| refusals | false claims about doubles, which were proven; none in the corpus (swept on four targets) |
| proven, refused before | a guard or a constant gives a `where` of a double; `x < 0.5` gives `x < 0.75` |
| compiler | 330 lines, 264 of them `ir/dgrid.go` |
| emitted text | none of the corpus's |
| compile time | constants of 1,200 bits where a claim names a double, none elsewhere: not measured |
