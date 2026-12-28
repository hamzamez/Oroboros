# Two words divided by any word

2026-12-28. [ADR 0309](../../docs/decisions/0309-two-words-are-divided-by-any-word.md). The one-walk trial ran two cases of the differential far faster than this compiler, and the reason was ours: a quotient past one word sent its dividend to the integers of any size.

## What was built

- `targets/theory/double.oro`: `equo`, `equor` (by a constant, by its reciprocal) and `equw` (by a word), a quotient in two digits; `remdw`, a remainder of any dividend; `esgn`, a sign put back on two digits.
- `ir/double.go`: `kept`, a quotient is one of the two words' operations; `dividesByWord`, the one question asked of a divisor of the run. `ir/exact.go`'s `oneDigit` and the verifier's `quotientInWord` asked for the instruction's premise, and are gone.
- `ir/llvm`: `divByWord`, the same on LLVM.
- A remainder whose quotient is proven a digit is marked (`Stmt.Digit`), and is one division on Go and the JVM, where it was two.

## Measured

On this machine by day, each pair in one run of `go test -bench`, 3 or 4 counts, all within 5%:

| Go | before | now | by hand |
|---|---|---|---|
| `mod64.oro`'s function | 345 ns | 3.2 ns | |
| `big-divmod.oro`'s | 144 ns | 5.7 ns | |
| a modular power, 61 bits (`bits.Mul64`, `bits.Rem64` by hand) | 5,300 ns | 711 ns | 693 ns |

| lines on Windows | before | now |
|---|---|---|
| `(a * b / 3) mod 2^64` | 23,015 | 20 |
| `a * b % n` | 8,329 | 21 |
| `examples/report/sales.oro` | 10,347 | 4,157 |

## Held to

- The theory's functions against ℤ on the drawn digit pairs (`TestTheDoubleWordsTheoryIsTheIntegers`).
- Whole programs against `math/big`: ten kinds of division, signed and not, at the ends of the sets and between (`TestAQuotientOfTwoWordsIsTwoWords`, `TestTwoWordsAreDividedByAnyWord`), four seeds. The sign dropped is seen (`PlantWideSignDropped`).
- The text: `TestAProductByAWordIsDividedInTwoWords`, with `PlantQuotientInAWord` the older rule.
- Three seeds each of the random residues, terms, guards, bit terms and programs.
- `num/period` and `report/sales` print the same under both compilers on Go, the JVM and Windows; `mod64`, `big-divmod` and the `u128` cases agree on every target.
- 104 tests that plant a fault in the files changed: 103 passed, and `TestAnExactValueComesBackIntoTheUnsignedWord` wanted `math/big` for a remainder two words now hold. Its dividend is wider now.

## A valid program refused, found on the way

`a mod w` for a small a and a w that may pass 2⁶³ was refused on every target: the rule that reads a natural's residue as the unsigned word's remainder looked at the dividend alone. Either operand decides it now (`TestAResidueByAnUnsignedWord`, `PlantModByItsDividend`). `mod` joined `/` and `%` in the rule for a dividend no word holds.

## Paid and bought

| | |
|---|---|
| run time | above |
| emitted text | 12 of 1,518: `period` (JVM), `sales` (Go, JVM, Windows), the two cases (Go, JVM, Windows), `lib/num/u128` (Go, JVM). None on the browser, which has no two words |
| proofs | 30,586 of 30,588 operations, from 30,581 of 30,583; 10,144 of 10,382 loops, from 10,152 of 10,390: the loops gone are those of integers of any size |
| refusals | one fewer kind, above; none new |
| compile time | not judged |
| made less general | nothing |

## What went wrong first

- The first test inlined 114 divisions into one `main`: past the JVM's 64 KB a method, and 90 seconds. It is two tests of 5 and 7 seconds.
- A differential run given four names kept the last, which matched no case, and said "all cases agree". It takes any number now, and refuses to agree on none.

## Not built

- By a word of the run on i686 (ADR 0309).
- A signed dividend by a divisor that may pass 2⁶³: still an integer of any size, or refused.
