# tablecopy: the run with storage over the whole corpus, and two kinds of table that were never freed (2026-12-19)

The plan's item "the run with storage, further" asked for the interpreter's table bound and a host's own storage. The run was widened first, to
see what stops it: maps, numbers, hashes, JSON, I/O, `os`, the library, 207 programs where there were 164, and tables to 2²¹ entries where the
bound was 2¹⁶.

| | before | now |
|---|---|---|
| programs, entries run | 164, 84 | 207, 114 |
| runs to their end | 622 | 824 |
| programs that lose storage | (1 of them) | 11, then **0** |

No storage was used after it was given back, or given back twice. Eleven programs lost some, for two causes, both on windows alone, whose storage
the compiler gives back itself.

## A loop begun with a table that is not its own

`acc = loop acc = t0 { …; else -> again(step(acc, i), i + 1) }` makes a table a round and drops the last. Where t₀ is nobody's here to give,
a constant in read-only data, the caller's, or one still used after, the variable was owned by no one and **every round's table was lost**: 199 of 199 in
`examples/big/limbs.oro`, whose t₀ became a constant when closed loops began to be run while compiling (ADR 0250, yesterday). Two of the witness's four
programs hold no constant, so the loss is older.

The rule was there, for integers of any size and for texts (ownership-research §2, `ir/contract.go`): what is given and is not the function's to
give, or is still held, is given as a copy, where a copy lets something be freed. It is every table's of words now, the copy its own rule, `array { t[k] : k }`. The
199 rounds take two regions in turn and one copy.

## A table of texts did not free its texts

`alloc(array { decimal(j) : j ∈ 0..n - 1 })` lost every text, and `os.Args()` the program's arguments at each call. Two reasons:
- a text made here is another name of its table of bytes since 2026-12-13, and what fills a table of texts was looked for by its root's type, which
  is the bytes'. So such a table was filled by nothing known, and freed shallowly;
- a number's text is given by a choice on its size, and only a text born in one place was taken as the table's. Made on every path is the
  question now, which a function's answer was asked already.

## A correct export that stopped (limbheld)

One run of the 207 programs' ended in a trap, "a value left the declared set": `big-negmid`'s `calc(6)`, whose answer is in its set and whose
intermediate is −10³⁰. Called from C it stopped: *bignum overflow: the declared range is too small*. ADR 0152 checks a set where it is claimed, and
leaves fixed limbs where an intermediate passes their width or their sign; it asked that of the values **demanded** exactly, and this one, which
fits two words, was demanded by nothing and held by the limbs all the same, for the sum that reads it. It is asked of what the rung holds
now (`beyondWidth`). The differential had the case and passed: it calls `calc(6)` with the 6 written out, and the program was folded.
In yesterday's compiler too; a program with its own `main` was not touched.

## Paid and bought

| | |
|---|---|
| memory | a loop of either kind no longer grows without bound on windows |
| run time | one copy of a table where a loop begins with another's; nothing the corpus measures |
| compile time | owed: the round's `-timing` |
| answers | an export of a bounded set past the word, with a negative intermediate, answers where it stopped |
| proofs, refusals | none changed |
| compiler lines | about 45 in `ir/contract.go`, 20 in `ir/release.go` and `ir/modes.go` |
| a rule made less general | none; the one rule of copying holds of one kind more |

Built and taken out: a function's table of texts saying that it owns them. Nothing read it, definitions being made functions after ownership is
decided.

## Witnesses

`TestALoopBegunWithAnothersTableFreesItsOwn` (four beginnings; `PlantTablesUncopied`), `TestATableOfTextsFreesThem` (five ways in;
`PlantPutByItsRoot`, `PlantPutBornAlone`), and `TestTheCorpusRunWithStorage`, which names what ends each run early; `TestAnIntermediateOnLimbsIsTheIntegers` (`PlantLimbsAskedOfDemand`).

## Not built

- A run that holds a double (`heron`) is not modelled, nor one past its budget (71 runs of 114 entries × 8).
- What a host hands back and keeps (a table of its own memory) is read by no run: the corpus's one such program is tally's, on Go.
