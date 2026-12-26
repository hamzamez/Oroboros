# What the library's first modules found in the compiler

2026-12-26. The library is written in the language ([std-compare](../../docs/std-compare.md) §4, [ADR 0297](../../docs/decisions/0297-the-librarys-design.md)), and its first modules ([codec](nextcodec-2026-12-26.md), [folds](fold-2026-12-26.md)), the
third round of Win32 ([winfive](winfive-2026-12-26.md)) and the book's session each brought what the compiler got wrong. One was a wrong answer. Each is mended at its cause, with a witness that fails without the mend (`cmd/build/nextrepairs_test.go`, `cmd/gen/nextrepairs_test.go`).

## What was wrong, by its algebra

**Who a term is.** A claim is asked of values, and one computation has to have one name wherever it is met.

| what was refused, or stopped the compiler | why | now |
|---|---|---|
| `if fits(t, s) { join(t, s) }`, the condition of the `where` asked just before | two texts of one computation, by what its claims rest on | one maker of a computation's text, for a choice, a loop and a table's rule |
| a function of the logic used in two claims | its table was named by its place in the first | an operand is the value it is, and has its place when the claim is whole |
| two texts compared with one, by `\|\|` | the first arm's fact dropped by a name | a comparison's fact is of its values |
| `p.lo` of a set of records in an `Option`: "p.lo is not bound" | a field and a module's name are written alike | the binder decides, as in a body |
| a loop over a constant table's text, in a `where` | its claims, true by their constants, kept it from being run | a claim true by its constants is no claim |

**What a claim covers.** An allocation's size and a row's elements are owed as an operation's fit is.

| | why | now |
|---|---|---|
| `b[a:h]` copied under `a <= h` of a claim: "cannot be proven to have a size" | a size was decided by intervals alone | what they do not say the prover is asked, of the function as it was before its proven claims were taken out of it: `next/csv` was refused where `a <= h` had been proven one line above and was gone (`ir/fit.go`, `withClaims`) |
| `var t := array { 1 : _ }` filled with 1 + i / 20 is not in `Array(1..9)`, "its elements are [0, 6]", and no table of pairs filled in a loop had a set | what a claim says of every element was never tried as what the loop keeps; and the storage, zeros at first, was owed the set | it is a candidate (`elemGoals`), and the set is asked where it stands |
| `head(all[0])`, a row out of a `var` table | its elements were asked nothing (the book's finding 384), and the compiler stopped | a row is a table |
| `round(F64, x + 1)`: may overflow (387) | the bound 2^1024 − 2^970, which is no double, rounded up | decided on ℚ |
| one definition with a `var` table at two kinds of value | what a store said of a table was kept by its place in the source | it is of that table |

**Who owns a storage.**

| | why | now |
|---|---|---|
| **a table put in another and written after: 14 for 12** (383), every target | a store asked who holds the storage of names, messages and kept functions, not of tables | refused, both places named; `alloc` is the copy |
| a round's text kept in a table beside the loop: the verifier stops it, on windows | the round's table was given back with the word | a table that outlives who lent it a word has its own |
| a table made while a claim is proven, used after | the proof is put away with what it made | it is made again |
| a text left in a cell by a function the host calls: clang refuses | the cell was made for a word | a cell holds its value as itself |

**What a name reaches.** One alias of two modules refused every program of the folder, one that uses nothing of it included (385): it is told to who uses it. A file and a target's part under one path were two modules, the file taken in silence (386): refused, both named. `tea` lent and handed on was named `…` (388).
A `}` too many ended a file in silence. On the browser a program that decodes a text inside an expression did not load. A map of tables is as its type says on Go and the browser, and refused in words on windows. A block that ends in an `assert` says its line.

**A notation's block.** Its value is computed while compiling, by a run.

| what was slow, or refused | why | now |
|---|---|---|
| `examples/json/why.oro`, 66 s for Go | a constant's block is read once ([ADR 0251](../../docs/decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md)), but not one whose value holds a table, and a grammar is a record of tables: it was run at each place that names it, six times, each asked every claim | read once, and each place has a copy of the tables: 28 s, the emitted text the same (`eval/notation.go`) |
| a grammar's program for windows, `examples/num/calc.oro`, 64 s | whether a loop ends is asked of each pair of its variables across each jump back, and what is known at the jump was set up and undone for each pair | set up once a jump: 30 s, the emitted text the same (`ir/sct.go`) |
| a block with a call in an arm its run does not take: "internal: a claim was asked of nobody" | the run ends the claims it comes to | what it never reached is thrown away with its code, and nothing is owed of it (`ir/askrun.go`, `unreached`) |

## What failed first

1. **Two makers of a computation's text.** The one text of a choice and of a loop was made in one place and a table's rule's in another, which did not mark what it had read: `linkrev` and `freq`, both of the corpus, were refused. There is one maker now.
2. **Asking for a name changed an answer.** The first form of that maker followed every name of a value, and following one writes in the prover's tables: `examples/win/mirror.oro` was refused, on windows alone. It follows only a renaming.
3. **Weakening the storage's rule** is of the kind that has gone wrong here before (a relation relaxed for one check weakens every check that reads it), so ten false programs were written first: a host given zeros, a lent buffer left with one, a payload, a part, a read before the filling. Each is refused by the claim of its own.
4. **And it went wrong all the same**, by a road none of the ten took: the rule asked whether the wider set is *held as* the narrower by comparing the host's types, and on windows every table's is one, a pointer. A join of the library wrote its rows eight bytes each and gave them to a kept search that reads four; the join came out empty. A random test of the library's found it, on this branch, and it reached no other. Two types are held alike now where the host's type **and** the bytes of an element are the same, the rule asks that, and **the verifier asks it of every table handed to a function or answered by one**, which it had not: either stops the program alone (`TestATableHandedOnIsReadAtOneWidth`).

## Paid and bought

| | |
|---|---|
| language | no word. Programs refused before are accepted; one shape that answered wrongly is refused |
| compiler | about 2,850 lines more and 190 fewer, comments among them, the containers', grammars' and relations' repairs and the stored answers of [answers](answers-2026-12-26.md) included |
| library | `csv.part`, `split.part` lose the run-time check of an end before a beginning, now proven; `csv.decode` states what it answers |
| proofs | the corpus, with 89 sources more: 20,580 of 20,582 operations, 5,280 of 5,427 loops (13,151 of 13,153 and 3,444 of 3,528 before); none lost in a program that was there. The 63 new loops with no proven end are parsers, closures and worklists of 13 new programs |
| emitted text | of 561 programs on three targets four differed, in the names of variables alone; with the rounds after it, `json/peg` (the grammar library's errors) and five programs of processes (who watches, the clock) |
| compile time | before the last gain, on a busy machine, ms: Go `jsonfmt` 523 to 506, `msort` 352 to 374, `weblog` 3,461 to 3,417, `ledger` 948 to 1,013, `linkrev` 252 to 314; Windows `jsonfmt` 1,289 to 1,358, `linkrev` 259 to 263, `weblog` 226 to 229. `num/calc` on Windows 63.5 s to 30.2, `json/why` on Go 66 to 28. To be judged on a quiet machine |
| the check | twenty-three tests, 1 to 20 s each beside three others |

## Not built

[not-built.md](../../docs/decisions/not-built.md), "From the library's first modules", with what the workers found and is left.
