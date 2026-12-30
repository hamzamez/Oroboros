# What reading the whole compiler found, its second half (2026-12-30)

A book explaining the compiler was written from its code. Its first findings are in [pairsjoined](pairsjoined-2026-12-30.md); these are the rest.

## What changed

- **Code nothing calls**: 14 files that held a comment and no code, some 40 functions and fields nobody read, 514 lines less. No text changed of any example swept, four targets.
- **A name in a refusal is of a length.** An operand was said by writing out what it is computed from, as a tree: 64 lines of `x = x + x - x` were a term of 2⁶⁴ parts, and the compile did not end. Past 400 parts it is said by its name. `PlantSaidOfAnySize`; 1.8 s now.
- **A double's `where` bounds it as its set does.** `x ∈ F64 where -1000.0 <= x && x <= 1000.0` and `x ∈ set { x ∈ F64 : … }` are one claim (ADR 0062), and `round(F64, x * x)` was refused under the first alone. Read from what the header assumes, before the body's first operation. `PlantDoubleWhereUnread`.
- **A loop of a known few rounds is worked out.** `p` doubled six times from 800 is 51,200 at most, and `round(F64, p * 2)` was refused: what a loop adds was bounded by its rounds (Theorem A), what it multiplies was not. A loop of at most T back edges has at its head only what T applications of its body reach, so for T up to 64 they are
  applied, whatever the step is. `PlantRoundTooFew`, `PlantRoundsNotWorked`. These two are raylib's walls 26 and 27.
- **Products of products, any number of them** (raylib's wall 46). What a term is computed from was a list that named the same terms again, three times longer at each product of two complex numbers: nine compiled in 2 s, fifteen asked for more than 4 GB. It is a set now, each once, and sixty compile in about 10 s on a machine busy with
  a check. `PlantComputedOfRepeats`; the test counts the names.
- **A number computed of a claim's variable, given to a host's operation**, is asked at the table's elements (the rest of wall 50). `bits(round(k)) / 256^j mod 256` has no formula, and at one element it is a byte; it was refused as "a term of the logic as a value". Only a definition of a target's part met it, for such a one is proven at each
  call and not once, which is left as it is. `PlantTermIsNoValue`. Roundelay compiles without the `alloc` its binding had for this.
- **A table's entry is said by the index a program reads it at** (the book's 408): *the entry at index 2 is 3*, where eight had counted from 1 and said *entry 3*.
- **Three refusals say more** (the book's findings 405 and 407): a table of texts is said by its length, where a run's number for each was written as if the program had it; the grid of a table of numbers is `10⁻²ℤ`; and that refusal has its line.
- **The last put of a text hands it over.** A text put in n cells took n shares and was given back once; it takes n − 1. Only where each other use comes before, on every path. `PlantLastPutShares`, `PlantLastPutUnordered`.
- **Comments of what was deleted** (the reducer, the type checker, the refinement layer, two library files that moved), and one refusal that named a file that is gone.

## Looked at and left

- On Go, `(a * b) % m` asks `h % m < m`, always true: Go's compiler leaves it out, read in its assembly. It also multiplies back for the remainder that `bits.Div64` has: one multiplication and one subtraction beside two divisions.
- A refusal's `false at:` naming numbers it is not false at: mended before, by the products of the model.

## Paid and bought

| | |
|---|---|
| compile time | not measured; one walk more over a header's assumptions where doubles are, one over the puts of texts; at most 64 more turns of a loop whose double is not bounded otherwise, and 2,048 a function |
| run time | a share and a release less for each text put more than once; not measured |
| proofs | none changed of the corpus, to be counted by the check |
| refusals changed | a double's `where`, accepted now; a name past 400 parts is said shorter |
| compiler lines | −514 by the removal, +130 by the three rules |
| language | nothing |
