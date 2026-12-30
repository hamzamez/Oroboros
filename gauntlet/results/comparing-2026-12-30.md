# Any two values of one set compared by their parts, and what a sort could not take

2026-12-30, on `after`. [ADR 0317](../../docs/decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md) lets a definition go by the cases of its set, and named comparing by the parts as work not built. `next/compare` is it:

```oro
sort.by(Row, t, compare.by(Row))      // by the fields in the order of their names; a pair by its first, then its second
compare.values(Row, u, v)             // below 0, 0 where u == v, above 0
```

Nothing in it is taken on trust. That it turns round when its arguments do and never goes in a circle is asked by the sort, of the set it is given. A variant is refused: nothing says which constructor is before which.

## What it met

Writing it was 37 lines. Sorting by it was refused for six reasons, each a hole of the compiler's:

1. **A claim over a loop was undecided**, though every round's state was known: the first of a table of three comparisons that is not 0. In a claim such a loop is now its rounds, one inside another ([ADR 0217](../../docs/decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md)).
2. **A number with a point was no text.** A sort's body is proven at texts and holds of whatever goes one to one into them ([ADR 0313](../../docs/decisions/0313-a-proof-at-texts-is-a-proof-at-every-sort.md)). Only integers, texts and truth values were taken so, with the reason that a double is not equal to another as a text is. That is true of a host's double and not of the language's, which has no NaN and one zero. So **no table of records with a price could be sorted at all**.
3. **Decimals that all happen to be doubles**, 3.25 and 1.5, are held as doubles, and there nothing knew that they are decimals of two places. A double known to be m·2^q is a decimal of k places where 10^k·2^q is whole, and the domain of the doubles already kept q.
4. **A decimal that nothing holds**, in a table that only a proof reads, was typed a double by default and refused: "12.3 is not a double". Where it is none its sort is N. Main's own, and without any sort: a table `{ 12.30, 1.25 }` given to a function that copies it.
5. **`u == v` of two truth values** said nothing in a proof on code: the target's operation was a name the prover did not know, where the one of texts was known since ADR 0186. It is that both hold or neither.
6. Tried first and taken back: asking each row written out by itself, which 3 made needless.

`TestAClaimReadsALoopOfKnownRounds`, `TestATableOfPricesIsSorted` (a price of three places, one above its set and an order that does not turn round are refused) and `TestCompareIsTheOrderOfTheParts`, thirty rows on each target against the order Go gives them.

## And a target is loaded once

hamza asked why a compile that fails loads the whole target. A refused program has not since 2026-12-24 ([partrefusal](partrefusal-2026-12-24.md)). What was left was a target whose own files do not load on the part a program needs, asked again whole. The part is closed, so what is wrong in it is wrong in the whole; the second load could only rescue a part that is not closed, which is a fault, and would hide it. It is gone.

It hid one. A program with declarations of its own beside it, a folder `go/`, that uses none of them loads a part with every file of that folder left out, and was told "a target directory needs at least one .oro file": the count was of the files kept. The whole was then loaded, 5.6 s and 285 MB on Windows, and nobody saw why. Such a folder is now a layer with nothing in it (`TestAProgramSaysNothingOfItsOwnDeclarations`).

`ORO_PART=1` still asks every refusal again and says where the two differ.

## Paid and bought

- **Compile time.** From an empty store on Go, beside other work: a sort of one integer field 8.4 s, of six 9.5 s, of a text and four integers 13.9 s, of five kinds at once 18 s; with a pair of a number and a truth value inside a record of five parts **52 s**. The sort's own proof is about 8 s of each, once a machine. The rest is that the order never goes in a circle, by cases over the parts, and a pair inside a record is cases inside cases. From the store the last takes 10 s.
- **Run time**: the order is a table of comparisons taken apart while compiling; not measured against an order written by hand: **owed**.
- **Language**: nothing. **Refusals**: fewer, those of 1 to 5.
- **Compiler**: 227 lines in, 33 out; the library 37.
- **Emitted text, proofs of the corpus**: every program of the examples (487) on each of the four targets gives main's text, but two a target, which differ in the numbers of their variables.

## Not built

- **That one order after another is an order, proven once.** `order.then` of two orders is an order whatever they are; proven of any two, a record's order would follow from its parts', and the cases would not multiply. It wants a law said of a function given to another, kept by name ([ADR 0320](../../docs/decisions/0320-a-function-of-the-logic-says-the-set-of-its-values.md) is a step to it).
- **A table of tables sorted** is refused, by main too: a row read there is not known an element of the table.
- An order of a variant's constructors. Hashing by the parts waits for a program.
