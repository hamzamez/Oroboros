# A constant in a claim's copy is its value

2026-11-29. The book's finding 145, found writing ADR 0192's program. With `few = 3` and
`fn show(b ∈ Bool) { io.print_int(if b { 1 } else { 0 }) }`, `show(k == few)` was refused, "not in normal form: few", on Go,
JavaScript and the JVM. The program is correct. So was `inc(k + few)`, and a `show` with no claim of its own.

## The algebra

A claim's condition is a term of the same λ-calculus as the program, and it is decided in normal form. `show`'s body claims
its call `print_int(if b …)`, and the claim holds a copy of the argument, under `show`'s binder. β substitutes `k == few`
for b as it was written, in the value and in the copy. The value is reduced on the way out. The copy is reduced again only
if something is left to reduce, and the test listed the cases it knew (an obligation, a length, a ground term, an equality
of products). A δ-redex, a definition's name, was not listed. Normal form has no list: no redex of β or δ is left. The test
now asks for a name the reducer unfolds (`Env.unfolds`), the definition of a δ-redex.

## What was built

`Env.unfolds`, asked where a where-mark's condition is read. `TestAConstantInAClaimsCopyIsItsValue`: an equality, a
comparison, a sum, no claim of its own, a string and two levels, on Go, JavaScript and the JVM, and the first on both
windows triples. Controls, refused for their own reason: a constant of another sort, and a `where` the constant breaks.
The fault, `PlantClaimConstantStuck`, gives the refusal that shipped.

## What failed first

The first string case read `string_of(k)` as a number's text. It is the character k.

## Not built

The test still lists β-redexes by case. None is known to be left in a condition; a condition's copy that does not reduce
alone stays as it is (ADR 0154), and a name left there is refused as before.

## Paid and bought

| | |
|---|---|
| bought | a constant in an argument of a definition that calls a claimed one |
| emitted text, proofs | byte-identical, 14,592 of 14,644 and 1,944 of 2,244 |
| refusals | none of the corpus changed |
| compiler | 24 lines |
| compile time | each where-mark's condition walked once more; not judged (no quiet machine) |
| run time, code size | none |
| less general | nothing |
