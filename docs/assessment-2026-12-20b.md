# Assessment: what a value is asked, and what the compiler already knew of it (2026-12-20, evening)

Taken as the plan set this morning ends: 22 commits since be5444c0 ([assessment-2026-12-20](assessment-2026-12-20.md)).

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, what a printer may move | **Done** (ADR 0256, [printermoves](../gauntlet/results/printermoves-2026-12-20.md)): a pure call of a host's object is of the object as it is; two wrong answers found by asking what licenses each thing moved |
| 2, witnesses at inputs unknown | **Done** ([blindtests](../gauntlet/results/blindtests-2026-12-20.md)), and not enough: §3.4 |
| 3, Go's packages, two programs | **Done**: `jget` and `byhour`, level with Go by hand ([jget](../gauntlet/results/jget-2026-12-20.md), [byhour](../gauntlet/results/byhour-2026-12-20.md)) |
| 4, one decision and one choice of representation | **Done in what was decided**: a loop's invariant is kept between decisions ([heads](../gauntlet/results/heads-2026-12-20.md)); a number is held by what its readers ask (ADR 0257, [demand](../gauntlet/results/demand-2026-12-20.md)), on JavaScript too. Its step 4 is the next plan's |
| 5, a host object a call leaves as it was; π's round | **Measured, and neither pays**: an archive's table of 100,000 entries is copied in less than the clock shows, where reading its directory is 8.3 ms; two requests of the heap a round are 4.1 ms of π's 406 |
| added: a notation's name, the book's findings | **Done** (ADR 0258, [notationname](../gauntlet/results/notationname-2026-12-20.md)): five of six findings, the sixth in [not-built](decisions/not-built.md) |

## 2. What this round established

- **A question asked backward is the one that was missing.** Intervals say what a value may be. Nothing said what is wanted of it, and four passes each kept a list of readers instead. Computed as a least fixed point, the number of low bits asked is a representation by itself: a generator read at its end went from 194 ms to 10.7 on Go.
- **Equality is a fact as order is.** The prover knew that one operation of the same values is one value, the intervals did not, and the judge of the texts did not. A property that three analyses each need is one relation, and it was written three times. That is the argument of [flexibility-research](flexibility-research.md) §10 again, with its second client.
- **A limit in rounds is a fact about a program's size.** Sixteen rounds of widening proved a grammar's machine in a small program and lost it in a larger one. What stops a bound is the loop's guards, which do not grow with the program.
- **Random programs compared with each other find what comparing with an answer does not.** Two laws of the same meaning found two values held in twice the room, both with right answers.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py be5444c0 HEAD`: **23.4 → 23.0 : 1**. The compiler 161,248 to 163,364 lines (`ir` +1,848, `core` +236), the tests +480. The language's programs 6,903 to 7,093. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,884 of 6,886 operations, the two a host map's count; 1,560 of 1,592 loops. Of the ranges the texts say, 1,512 have no reason in the text, where 1,589 had none.
- **Random functions refused**, of 1,200 that mix sums, shifts and loops past the word: Go 22 to 0, windows 11 to 0, the JVM 29 to 0, JavaScript 5 to 4.
- **Run time**: the generator above, windows 98.9 ms to 7.3, JavaScript 213 to 46. π and Catalan's numbers unchanged, nothing of theirs having changed.
- **Compile time**: ten dear windows programs from cold 142.6 s to 61.8; warm, most even, the dearest of the evening's `num/ledger`, 2.13 to 2.48 s.

### 3.3 Soundness: the round's findings

Four wrong answers had shipped, and are fixed: two of what a printer moved past a call; and two of JavaScript, whose integer was rounded past 2^53 before its low bits were taken. Two more faults were of the day and reached local main, not origin: a fact of an integer left on its residue, which took live code for dead, and a correct
program refused on windows. Both were found by the test of random functions on four targets, run longer than the check runs it.

### 3.4 Process failures

1. **Six of the eight checks from scratch failed**, some two and a half hours. No one failure was a surprise afterwards: witnesses gone blind, four of them by the last step, a test that reads every program, an independent reader that lacked the law. Each was named by the change and was not run by the step.
2. **A merge with a fault in it.** The day's random test drew 30 functions and passed; 1,900 found two faults. The longer run was to come before the merge and came after.
3. **My own tests that could not fail**, three of them: one asked a stage the program has none of, one was rescued by the prover, one did not read what it was for. Each was found by taking the fix away, which is to be done before the test is believed.
4. **A name followed for ever**: a new step of the judge ran twenty minutes before it was looked at. A run that took 34 seconds and has taken five minutes is stopped and read.

### 3.5 Direction

Two thirds of the round was the compiler's and a third the programs'. The programs were quick, because what they needed had been built; the compiler's part was asked for by measurements of the rounds before. The standing goal goes first again.

## 4. The decisions

ADR 0256 and 0257; and ADR 0258, hamza's: a notation is written with its module, and bare only where a file asks, `use grammar (peg)`.

## 5. The next plan

1. **The unsigned word as a reading** ([demand-research](demand-research.md) step 4; hamza, after the push): one carrier of 64 bits, and signed or unsigned said by what reads it. Go's printer first, stopped if a program is slower. With it the quotient that fits a word and is asked for part of it, owed by a law.
2. **The witnesses a change may blind are run by the step that makes it**: the planted half of every test alone, in minutes, so that a fault no longer seen is known before a check from scratch. Measured first.
3. **Go's packages, two programs**: the files of a tree that are the same, by `filepath.WalkDir`, whose callback answers an error, and `crypto/sha256`; and a feed read by `encoding/xml`'s token stream. hamza may name others.
4. **One relation of equality**: the prover's congruence, the intervals' numbering and the judge's, each written apart. A research step: what one such relation would be, kept or asked, and whether it is the propagators' second client.
5. **What a parse promises of its events** (the book's finding 333), if its invariant can be proven once for the library.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar; MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a structural conversion memo, lazy congruence and `GOGC` (each measured); the
plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests. And, measured now: what a call leaves as it was of a host's
object, and the two allocations of π's round.

## 6. For hamza

1. **Push**: local main, with the book up to date to L153 and its notes read to B32.
2. **The compile-time accept**: `check -timing -accept` on a machine not in use, owed since 2026-12-19.
3. **The editor's extension**: a notation's block is text there, committed and not published.
4. **A measure a program states** (`decreases`): still not recommended; nothing but the grammar's machine needs it.
