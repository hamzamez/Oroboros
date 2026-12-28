# Assessment: one name for each state, and a library (2026-12-27)

442 commits since [assessment-2026-12-25](assessment-2026-12-25.md), in five batches, the last two merged as one, for a rule of 30: two days of several workers. ADR 0294 to 0306. The full check passed on `cdd2d6adc`.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, loops inside loops, each row at its corners, claims numbered | **Built** ([loops](../gauntlet/results/loops-2026-12-25.md), [corners](../gauntlet/results/corners-2026-12-25.md), [claimends](../gauntlet/results/claimends-2026-12-25.md)). The corners found five wrong answers, the numbers of claims twelve |
| 2, the states named, with one check beside the old rules | **Built** ([states](../gauntlet/results/states-2026-12-25.md)), and the first of the old rules deleted after it: `epoch`, `window`, `keptin`. What is left of them is ownership's. A second judge runs each function against hosts that promise no more than they say ([epochs](../gauntlet/results/epochs-2026-12-25.md)) |
| 3, a definition decided once | **Begun.** A long question of arithmetic is answered once a machine ([answers](../gauntlet/results/answers-2026-12-26.md)): `freq` after an edit 4.4 s, from 12.9. A claim's invariants are sought of what it rests on: `infer` 25 s, from 103 ([modular](../gauntlet/results/modular-2026-12-26.md)), and of the nearest loops first ([nearfirst](../gauntlet/results/nearfirst-2026-12-27.md)). What a proof stores is now a function of its own text ([ownproof](../gauntlet/results/ownproof-2026-12-26.md)). Left: [modular-research](modular-research.md) §4, items 2 to 5 |
| ownership, `implicit`, COM | `k ↦ sound` and `implicit` are built ([views](../gauntlet/results/views-2026-12-26.md)). COM is built, `J.of(p)`, with an object of the program's own that Windows calls ([shortcut](../gauntlet/results/shortcut-2026-12-26.md), [interfaces](../gauntlet/results/interfaces-2026-12-26.md), [ownobject](../gauntlet/results/ownobject-2026-12-26.md)). A C struct owns what its parts own, and a number that names a thing is a kind (ADR 0305, [structowns](../gauntlet/results/structowns-2026-12-27.md)). Who keeps what is still asked in four places |
| facts carried with what they rest on | **Counted before it was built** ([edits](../gauntlet/results/edits-2026-12-26.md)): a verdict kept by its support would save under 3 s in the worst of four programs. Not built |
| 4, what a quiet machine is owed | not begun: the machine was never quiet |
| 5, a table of C's `float` | not begun: the mesh that wanted it has other walls first |
| 6, one resolution of names; the hosts; the book; a test keyed on what it reads | The names: not begun. A test is keyed on the target files it reaches ([testreads](../gauntlet/results/testreads-2026-12-25.md)). Win32's fifth to eleventh stages, 7,727 functions drafted. The book's 376 to 389, but for 390 |
| **not in the plan**: the standard library | hamza agreed to its design ([ADR 0297](decisions/0297-the-librarys-design.md)) after two sessions had written one each. Sums and codecs, containers with their laws, relations and rules, grammars with errors, Prolog, files, servers, matrices and ways are in `lib/next/` |

## 2. What this round established

- **47 wrong answers were found and mended, 26 of them in main as shipped.** The largest family is again a claim owed and asked of nobody. Another is Windows' declarations: a failure read as a handle, or a list that ends early and says nothing.
- **Numbering what is owed finds more than searching for what is wrong.** Once each claim had a number, and the compiler stopped at a number nobody had asked, the twelve wrong answers of [claimends](../gauntlet/results/claimends-2026-12-25.md) were found. One of them: `fn bump(x ∈ 0..5 inout)` could be given 500.
- **The library's workers found what programs had not**: what a header says of a function it is given, where that is no range ([givensets](../gauntlet/results/givensets-2026-12-26.md)); a natural number of one digit printed as another type ([naturals](../gauntlet/results/naturals-2026-12-26.md)); a search of files that ends early. *A library says a thing in general, and so says it where nobody had looked.*
- **Counting saved two buildings.** The propagator network and the verdict by support were both the plan's, and both have little left to do. A day of counting against weeks of building.
- **The library did not use itself**, and hamza saw it: Prolog read its notation by hand beside a library of grammars, and a digit was defined in eleven files. Nothing asked. A test now does (`TestTheLibrarySaysAThingOnce`).
- **A verdict kept under a text must be a function of that text.** A proof's calls were counted from the program that asked, so one text had two verdicts, and which of them was stored was chance. *The question to put to each store is what else the answer read.*
- **A design was simpler than the one decided.** ADR 0304 had a word in a notation's header for the text that holds the program's expressions. hamza asked twice why it was needed, and it was not: a notation is one function of its text and of `of`, and what of it can be known while compiling is.
- **A correct program was refused by what was compiled before it** ([ledger](../gauntlet/results/ledger-2026-12-27.md)). No test saw it, each beginning from a store of its own or none. Compiling every example on one store did, and that is asked of a branch before its merge from now on.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **9.0 → 7.2 : 1**, the first large move in the language's favour. The compiler 196,379 to 215,743 lines, the language's programs 21,786 to 30,103, the library most of the new ones; the declarations of hosts 133,088 to 138,053, counted in neither. The compiler still grew by 19,364 lines in a round that was to make it smaller, 3,539 of them tests.
- **Proofs**: 25,656 of 25,658 operations and 6,190 of 6,382 loops before the last two batches, 26,572 of 26,574 and 6,581 of 6,777 after them (29,747 of 29,749 and 7,034 of 7,268 with the batch merged on 2026-12-28, of 2,824 runs), from 13,136 of 13,138 and 3,438 of 3,522. Runs: 2,680, from 2,244. The loops not proven went from 84 to 196; which they are has not been read, and that is owed.
- **Compile time and run time**: not judged. The last reading said 1.92 times the baseline, on a machine with other work on it. Two causes were found since, both of searching for what cannot help: a claim's invariants in every loop of the program ([nearfirst](../gauntlet/results/nearfirst-2026-12-27.md)), and an end for a value that has none ([hostends](../gauntlet/results/hostends-2026-12-27.md)). `who` takes 28 s where it took 76, and the largest program at hand 14 where it took 25. A reading on a quiet machine is owed still.
- **Languages against their references**: not measured this round.

## 4. Process

- **The full check of the batch before found fourteen things** that the batch's own tests had not ([reread](../gauntlet/results/reread-2026-12-26.md)). One was the compiler's own, a program read back from its text that was another. A list of quick rules is asked before each run since.
- **The full check of the day before ran for over two hours beside other work.** Short tests are asked first now, so a fault of bookkeeping is told in the first minutes ([shortfirst](../gauntlet/results/shortfirst-2026-12-26.md)). The run is still about an hour for a batch of this size, where the rule says 26 minutes.
- **The batch before this one was too large**: a run over it read nearly everything. This one was kept small, by leaving a branch out of it that was ready; that branch then held the mend of a fault this one had, so the two were merged as one after all.
- **A rule for Windows' silent pointers was wrong**, and its own stage found it: a direction says who writes, and not until when ([wineleven](../gauntlet/results/wineleven-2026-12-26.md) §3).
- **I overwrote a program of the repository** by writing a file and looking whether it was there in one command. It was restored from git. The look is a step of its own.

## 5. The next plan

**The compiler's middle, carried on, and the library on top of it.** By dependence:

1. **Who closes a handle of Windows'**, said of each function that gives or takes one, by its page: then a file never closed is refused (hamza, 2026-12-27), as a device context never released is. *Built the same night, and in this merge ([ADR 0306](decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md), [handles](../gauntlet/results/handles-2026-12-27.md)): of 204 programs one forgot a handle. So is what another function ends, 114 kinds of handle ([hkinds](../gauntlet/results/hkinds-2026-12-27.md)).*
2. **Who keeps what is asked in one place** ([ownership-research](ownership-research.md), its step 7), of memory, an object and a struct alike.
3. **A definition decided once** ([modular-research](modular-research.md) §4): a definition's header inferred and stored, a call closed and opened where the header is not enough. It is the compiling of long programs, and `who`'s 28 s from nothing.
4. **What the library asks of the language**: a part of a record lent; a set as a header's parameter; several bodies, chosen by proof. Then its names leave `next`.
5. **What a quiet machine is owed**: the compile time of five rounds; processes against programs by hand; what each of the library's modules costs beside the same by hand.
6. **Beside it**: the hosts, by workers; the book's findings; one resolution of names; a table of C's `float`.

**Deliberately not next**: CLAUDE.md's list, and with it now a verdict kept by its support.

## 6. For hamza

1. **The push of main.**
2. To read when there is time: ADR 0297, 0298, 0302, 0303, 0304, 0305 and 0306 first, then the others from 0278.
