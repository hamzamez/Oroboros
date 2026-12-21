# A residue is no value to relate: a wrong answer, fixed, 2026-12-21

Found by `TestATermOfTheRingIsItsValue` with a fresh seed (263022816689) in the plain check of the module's rename, on Go and windows,
and present at 1023c280, before that night's work: the term `x - y + b`, x and y one value `1000 + a` past the signed word, answered
2⁶⁴ + b. It needed the program's other terms beside it (`f0` and `f1`, by bisection), which put the function in the big integers and
the double word.

## The chain

1. The demand (ADR 0257) held a part of y, `(1000 + c) - (c - a)`, as its residue mod 2⁶⁴ read signed, and wrote the whole value back
   as `the (int 0 2⁶⁴−1) (u64-of t)`, right: the unsigned word's value of the residue t.
2. **The relational analysis read `u64-of` as the identity** (`ir/relate.go`), by a premise its comment states, "a conversion back is
   placed only where the integer is in S", which the words pass keeps and the demand does not: here t is negative past 2⁶³, and u64-of(t)
   is t + 2⁶⁴. y's term was then the residue t, an atom whose fact is the signed word, and the Omega test "proved" y inside it.
3. The rung took y into the big integer by the signed word's conversion (`big-of`, not `big-of-u64`), the words pass then wrote y's sum
   in the signed word with an ascription of 0..2⁶³−1, and `x − y`, x exact in the big integers, was 2⁶⁴.

## The fix

A conversion between the words is the identity exactly on the integers both hold: `u64-of` of a value in 0..2⁶³−1 and `int-of-u64`
likewise; elsewhere it is no linear function, and its value is an atom, its own fact exact (`u64Of`). `PlantResidueReadThrough`
restores the reading; `TestAResidueIsNoValueToRelate` runs the seed's terms on Go and windows, and sees the wrong answer with it.

## Paid and bought

- **Compiler**: 10 lines of `ir/relate.go`; one planted fault, one test (46 s, the seed's 25 terms on two targets).
- **Proofs, emitted text**: to be measured by the check.
- **Not fixed here**: the other finding of the same check, `TestWhatIsAskedIsAnswered` (seed 387707296774), a correct program refused on
  the browser and IR_P unverified on windows; no wrong answer.
