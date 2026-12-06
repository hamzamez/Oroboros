# A decimal at a double rounded silently since the switch (2026-12-06)

Found while moving `ir`'s tests onto the evaluator (assessment-2026-12-06 §5 item 2), on its first file.

**What was wrong.** ADR 0086 (and 0188, the field ℚ): a numeral is exact, and a rounding is the one lossy operation, written
`round(…)`. `0.1` is one tenth, which no double holds, so at a host's double it has no representation and is refused, saying
so. The old compiler's lowering refused it (`ir/lower.go`, "is not a double, and a numeral is exact"), and `ir`'s test
`TestANumeralOutsideF64IsRefused` held it, through the old pipeline. The evaluator builds no lowering, and since 5(d) the
compiler printed `go.`f+`(x, 0.1)` as Go's `return (v0 + 0.1)`: x plus the double nearest one tenth, a rounding nobody wrote.
The test kept passing because it ran the code that no longer ships: a path nothing runs is a path nothing checks, and here a
test of a path nothing ships.

**The fix.** The rule is a fact of a literal held as a double, whatever else the function does, so it stands at the head of
the numbers' selection, which every path runs (`ir.exactDecimals`, `selectBoth`), not in the doubles' pass, which runs only
where something rounds onto F64. 0.5 compiles; 0.1, 1e-400 and 1e400 are refused, each saying `round(F64, …)`.

**Its fault and witness.** `ir.PlantDecimalAtDoubleRounded` lets 0.1 stand at the double; `TestANumeralOutsideF64IsRefused`
now runs in `cmd/gen`, by the compiler that ships, both ways.

**Paid and bought.** Lines: `ir/doubles.go` 26 in, `ir/numbers.go` 3; the test moved (29 out of `ir`, 37 into `cmd/gen`).
Refusals changed: none in the corpus or the book (732 emitted, 355 refused, as before): no program of them puts a decimal at a double, which is also why nothing caught it. Emission: byte-identical. Compile time not judged.

**What it says of the plan.** Every test of `ir` that builds its IR by the old pipeline is a test of a rule the old lowering
may have held alone. Moving each one by compiling its program with the compiler that ships, not by translating its helper,
is the way it shows whether the rule survived.
