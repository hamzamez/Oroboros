# The solver makes less garbage (2027-01-01)

160 first compiles were profiled, 80 programs on Go and on Windows, for [the assessment](../../docs/assessment-2027-01-01b.md) §2. The garbage collector is 28% of them, and two thirds of the time spent asking for memory on Go is the prover's. Inside the solver one function, the search (`quick.unsat`), made two thirds of it.

## Two mends, neither of which can change an answer

1. **The search's buffers are its depths'.** At each choice the search made a list of the disjunctions still open, and another of what it gives the next depth. A depth is entered again only when it has been left, so each depth has two buffers and keeps them.
2. **A choice that cannot be the one is not asked about.** The disjunction to choose on is one that the values in hand break, with the fewest disjuncts open. Every one was tested against the values, also after a broken one with fewer had been found.

## Measured

Processor time of a first compile for Go, in seconds, the least of three in turn, beside a running check. The emitted text is the same:

| program | before | after | |
|---|---:|---:|---:|
| `logic/linkrev` | 11.08 | 6.47 | −42% |
| `files/photos` | 13.25 | 10.20 | −23% |
| `graph/hills` | 25.86 | 22.64 | −12% |
| `access/who` | 32.62 | 29.03 | −11% |
| `num/balance` | 18.67 | 17.94 | −4% |

These are the programs that ask the solver most. The median program spends little there and gains little.

## Paid and bought

- **Bought**: the table above.
- **Paid**: 12 lines, and the buffers of the deepest search held while the context lives.
- **Code, proofs, refusals**: none changed.

## Left

What the search still spends: the simplex's check 12 s of its 68 on Go, finding a column in every row by a search in each; testing the values against the disjunctions; and whether one has moved.
