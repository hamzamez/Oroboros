# Three right programs that were refused, 2026-12-31

`gauntlet/notbuilt.txt` held three claims of plain arithmetic the prover could not follow, all met by [numbers](numbers-2026-12-26.md). Each is one law the procedures had not been told.

## The division's equation

```oro
fn whole(a ∈ Int, d ∈ Int) () where d != 0 ensure a == a / d * d + a % d { }
```

By a constant, `/` and `%` are read as the q and the r of one division (`divide`, `ir/prove.go`). By an unknown each was a symbol with its bounds, and nothing said the two were of one division. **a = (a / d) · d + a % d for d ≠ 0** is
the theorem that defines them, toward zero, of any signs. It is said where a program multiplies a quotient by its divisor (`quotientOf`), so a program that takes a remainder alone pays nothing for it. `int.euclid`'s two lemmas are now had
without a step. `PlantDivisionUntied`.

## An arm no run comes to

`g(r) <= g(m)`, by a lemma, against `g(m) < g(r)`, the function's own `where`: the arm m ≥ r is empty, so m < r holds in it. A claim's attempts take what is known of its own values, m and r, and the contradiction is of g's. **Ex falso
quodlibet**: before a claim refuses the program, the point it stands at is asked whether it is come to, of all that is known on the way (`neverCome`). It is asked there and nowhere before, because a claim that follows does so of its own values.
`PlantContradictionUnasked`.

## A call at a choice

`common(abs(r), d) == common(abs(r), d)` was refused, the two sides written alike. `abs(r)` is a choice, -r or r, so the argument had no one term and each call was a new value. **f(c ? a : b) = c ? f(a) : f(b)**, which the prover had for a
table's reading and its length (`ofChoice`) and not for a function. An argument of more than four choices is left as it was. `PlantChoiceInACallUnread`.

## What was tried

`TestAQuotientTimesItsDivisor`, `TestAnArmThatContradictsItself` and `TestACallAtAChoiceIsAChoiceOfCalls`: eight claims taken and six false neighbours refused, each rule's fault planted. The first form of the second rule did nothing: it took
what is known at the head of each region, and a lemma's answer stands after it.

## Paid and bought

| | |
|---|---|
| bought | three laws; three cases out of `gauntlet/notbuilt.txt` |
| emitted text | 488 examples on Go, each the same |
| compile time | the 488 together from an empty store 953 s and 955, beside other work; the three programs that prove number theory (`balance`, `lights`, `unitless`) 122.4 s and 117.6, one reading each |
| a refusal | asks one question more, whether the point is come to; its time was not measured apart |
| compiler | 122 lines of `ir/prove.go`, a third of them comments |
| rules made less general | none |

## Afterwards, 2027-01-01: a rule it made needless

`undone` (shrink-2026-12-20) said 0 ≤ a − (a / b)·b < b for a ≥ 0 and b > 0, where a question holds the product of a quotient by its own divisor. This step's equation, n = q·d + n mod d, holds under the same condition and gives the same, since 0 ≤ n mod d < d. The night check found it: with `undone` switched off,
the two claims of `TestAProductGrowsWithItsFactor` that rested on it were still proven. It is deleted, 34 lines, and the two claims are held to the equation: with that one off they are refused.
