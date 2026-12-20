# Assessment: five programs on Go's packages, and what each asked of the compiler (2026-12-20)

Taken as the plan set 2026-12-19 ends: 23 commits since 2836765b ([assessment-2026-12-19](assessment-2026-12-19.md)), in eighteen hours.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, an order between an unsigned word and what may be negative | **Was done as that assessment was written** (ADR 0254) |
| 2, Go's packages, two programs | **Five**: `base64`, with the law that decoding undoes encoding proven of every alphabet and length; `csvcut`; `grep`; `unzip`; `shrink`. Each level with Go by hand or faster ([base64](../gauntlet/results/base64-2026-12-19.md), [csvcut](../gauntlet/results/csvcut-2026-12-19.md), [grep](../gauntlet/results/grep-2026-12-20.md), [unzip](../gauntlet/results/unzip-2026-12-20.md), [shrink](../gauntlet/results/shrink-2026-12-20.md)) |
| 3, a notation's faults and its price | **Done, the price in part**: a block nobody reads is asked; a fault is a value, at the file's line and column ([notationfault](../gauntlet/results/notationfault-2026-12-20.md)); `pegjson` 10.6 s to 5.4 on Go and 9.7 on windows |
| 4, findings 325 to 327 | **Done** ([litspec](../gauntlet/results/litspec-2026-12-19.md), [sortends](../gauntlet/results/sortends-2026-12-19.md)) |
| 5, Catalan at C(1500) | **Done**: 1.17 times Go to 0.91 ([tokenpath](../gauntlet/results/tokenpath-2026-12-20.md), ADR 0255) |
| added, the loops not proven to end | **Done**: 1,435 of 1,561 to 1,543 of 1,573; what is left a file, a message, parity or a grammar decides ([goeson](../gauntlet/results/goeson-2026-12-20.md)) |
| hamza's: the check trimmed, the redundant tests | **Done**: a merge plants what its branch affects, the night all; 20 of the 73 slowest tests are redundant by the search's sense, and none is worth deleting ([redundant](../gauntlet/results/redundant-2026-12-20.md)) |

Left of it: the digits of π's round, if a profile says it pays.

## 2. What this round established

- **Programs find what suites cannot, at a rate.** Four of the round's five wrong answers came of writing or testing a program on a package, and each program asked for one general law and got it: `shrink` that a product grows with its factor, `unzip` that a handle out of a
  host's table is a value, `grep` that a table has one length. None was a feature for the program: each changed what the book's own examples can prove.
- **A check of one order is no check of another.** W18 asks the IR's order of reads, and a printer moved a read past a call that writes. Both were right by themselves. What a printer may move has to be licensed by the facts the checks used, and that list does not exist.
- **A name for a value is asked from the wrong place.** The second wrong answer, the loop's guard that ordered two names and no sum, and the step too deep to follow are one shape: a fact is held by a name, and the value has several. It is the carried-research's subject again.
- **What a compiler learns makes its tests blind.** Eleven tests failed at the night's check, and seven of them for this: the compiler had a second way to the fact the fault took away, or knew the input. ADR 0254 made the differential's inputs unknown; the witnesses' were left.
- **A claim computes nothing** was said by the book and was false: an invariant's product past the word was multiplied in each round.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 2836765b HEAD`: **25.1 → 23.4 : 1**, the largest fall of a round. The compiler 158,976 to 161,248 lines (`ir` +1,383, `eval` +375), the tests +673. The language's programs 6,324 to 6,903. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,700 of 6,702 operations, the two a host map's count; 1,543 of 1,573 loops.
- **Run time on windows, against Go by hand**: Catalan's numbers 0.91 at C(1500) and 0.86 at C(3000); π unchanged at 0.88.
- **Compile time**: 48 s of the examples' 162 of analysis were of functions nothing had changed, and are not asked again. The base64 law 9.1 s to 3.6 and 2.3 GB to 0.7. A false claim of four products is refused in twice the time it was.
- **The check**: a plain one 6 to 8 minutes; with every planted fault 26 to 28, where by day it had been 43 with fewer.

### 3.3 Soundness: the round's findings

Five wrong answers: a claim proven by another function's purity; a program's own `out` read as the language's; two texts always equal in a notation's run, of the same day; a window read again in a loop after its end; a window's read printed after the call that writes it. The last two
had shipped since November. Three correct programs refused, all for a value whose type was kept from before a fact changed it.

A search was added that reads no example: loops drawn at random, each the compiler proves run from every small start, 6,777 proven of 30,000 and every one ending.

### 3.4 Process failures

1. **A rule deleted as dead was not**: it kept a large constant from overflowing Go's `int`, and only the night's faults showed it. A deletion waits for a check from scratch.
2. **Seven witnesses gone blind, found at the merge and not at the step that made them so.** The tests named by a step were run, and not those whose fault the step gives a second way round.
3. **A limit in a new rule hid a program's facts**: the first 200 were read, the reduced cases passed and the program did not. A reduced case says nothing of a program's size.
4. **A law stated where its premise cannot hold** cost a refusal twenty times its work, and was seen by a planted fault's count and by nothing that times compiles.
5. **The slow command I had told myself never to run**, `du` over Go's cache, once more.

### 3.5 Direction

The pace asked for was two programs and the round gave five, because each stood on what the one before had built: that is the argument for keeping the standing goal first. What is dear now is not the programs but their being checked one at a time against the same four analyses.

## 4. The decisions

ADR 0255, a token is consumed once on every path of its callee; ADR 0251 item 3 and 0191 item 3 as built. Nothing was decided that was hamza's.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **What a printer may move, against what each check asked.** For every freedom of the four printers (a value written at its use, a read moved, a statement dropped), the fact that licenses it, and the IR's checks whose order it assumes (W11, W12, W14, W18): a table, each line with a planted fault, or the freedom taken away.
   Both of `unzip`'s wrong answers were a line of it.
2. **Witnesses at inputs the compiler cannot know**: one hidden input for the tests as ADR 0254 made one for the differential, and the planted faults whose program is constant moved to it, so that what the compiler learns next does not blind them.
3. **Go's packages, two programs.** A JSON reader by path, over Go's `encoding/json` token stream, whose decoder lends an object a later call ends (ADR 0069's trigger); and a log summed by the hour, by `time` and `text/tabwriter`. hamza may name others.
4. **One decision of a function and one choice of representation** ([rewrite-research](rewrite-research.md) §3.6, §3.7), what [carried-research](carried-research.md) and [rho-research](rho-research.md) point at and this round gave three more instances of: a research step first, its design put to hamza.
5. **What a call leaves as it was, of a host object** ([not-built](decisions/not-built.md), ADR 0191), and the digits of π's round: each if a measurement says it pays.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar; MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; the propagator network until a second client asks; selection of tests by
dependencies, a structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two numerals (each measured);
Karatsuba in place until a program reaches it. And deleting slow tests: the search was made, and what could go is not worth its risk.

## 6. For hamza

1. **Push**: local main is 66 commits ahead of origin, checked with every planted fault at bae975b7; the branch is ahead of it by what is not yet merged.
2. **The compile-time accept**: `check -timing -accept` on a machine not in use, owed since 2026-12-19.
3. **A measure a program states** (`decreases`, as Dafny has it): is it wanted? Nothing of the corpus needs it but the grammar's machine, whose end it could not say either.
