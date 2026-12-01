# Assessment: TinyRetroPad whole, and the host's addresses

2026-12-01. Deliberately **not** an ADR. It follows [assessment-2026-11-30](assessment-2026-11-30.md).

Written at **36 commits in two days**, 14 of them this session's and 22 the book's, six past the rule. The round wrote **four ADRs** (0198–0201), **16 result documents**,
two research notes and an audit.

> **Short answer. TinyRetroPad is whole, in the language, on both triples. Eight wrong answers or false proofs were found and fixed, three of them by random
> programs with an oracle, which are the first thing the check has that finds. And the round's other half was one sentence nobody had asked: what does the
> host do with an integer a program gives it? A program could crash Windows' own code with no address in it but a number. Each such place is now a claim, a
> kind, or a symbol only the host gives, and the audit of the other declarations found four more. The ratio fell again, 31.5 to 28.0 : 1.**

## 1. What the last plan asked for, scored

| # | item | outcome |
|---|---|---|
| 1 | a conditional that writes is a join point | **Done** (unitjoin, joins, ADR 0198) |
| 2 | what decides each claim | **Done** (setclaim), three false proofs before it (ownvar) |
| 3 | TinyRetroPad's fonts, printing and window | **Done**, whole (trpdocument, trpwindow, ADR 0199), and its right click since (lent) |
| 4 | finding 180; a cell's `x'`; finding 137 | 180 **done** (prodelems); `x'` drafted on the branch `cell-prime`; 137 **not started** |
| 5 | the fault shapes as differential cases | **Done**, and more: random programs with an oracle, 40 a run (loopcarry) |
| 6 | G4, and G3's tally, on windows | **not started** |
| 7 | the run table, binary search, the merge's `ensure` | **not started** |
| 8 | further Go packages | **not started** |
| Q | the quiet machine | **not started**, the third round |
| — | not planned: what a window procedure is lent, and what a program sends | **Done** (noaddress, ADR 0200; winclass, ADR 0201; the audit) |
| — | not planned: the book revised whole by a session of its own | **merged** (870f707b), with a protocol between the two |

Items 6 to 8 moved by nothing. What took their place was a memory hole, which the rule puts first, and it had three more under it.

## 2. What this round established

### 2.1 A refinement has an end, and it is the host

Every claim so far was about a value's set. "This integer is the address of an NMHDR" is not one: no integer has it, and nothing a program computes can
establish it. It is a fact about where the value came from, so it is a symbol the logic knows nothing of, and **only the host's
declaration gives it** (ADR 0200). One mechanism covers a message's lParam, an INIT_ONCE's field and a queued message. Where the fact holds for a value's
whole life and the value is made in one place, it is a kind (ADR 0201): a window's class, a search's handle.

What neither covers is a fact that **ends**: a search after its FindClose, a block after its GlobalFree. That is ownership, and the answer taken (hamza) is to
not have the value: a scope, as a buffer is one.

### 2.2 Random programs find

Two assessments said the check finds nothing. Given an interpreter over ℤ as its oracle and terms drawn at the source, 40 programs a run found two lost updates and led to
a rule that captured a binder (findings 200 and 205's kind), each standing for two weeks or more, under a corpus of 140 programs that never wrote the shape. It costs 32 s a check.

### 2.3 A whole program is another thing than its modules

TinyRetroPad's twelve modules compiled apart. Together, with everything inlined, they took 28 s, and 5.7 s with a definition
specialized to the slot it is lent and kept. A window's state needed an `Option` and a table, a join point over a record, and a loop that carries one. No module
had asked for any.

## 3. Are we on the right track

### 3.1 The balance of effort

| | 2026-11-30 | **2026-12-01** |
|---|---:|---:|
| **compiler** (`core`, `emit`, `ir`, tests included) | 140,680 | **145,621** |
| of which tests | 32,940 | **33,179** |
| `core` / `emit` / `ir` | 39,197 / 49,790 / 51,693 | **41,612 / 51,880 / 52,129** |
| Oroboros written (`examples/`, `lib/`) | 4,467 | **5,193** |
| the language in nodes | 26,960 | **31,483** |
| acceptance programs | 1,988 | **1,984** |
| hand declarations (`targets/*.oro`) | 10,755 | **11,034** |
| overall | 31.5 : 1 | **28.0 : 1** |
| (`emit` + `ir`) : `core` | 2.59 : 1 | **2.50 : 1** |

`python gauntlet/balance.py --nodes 34fb550b 922db5b3` reproduces it. The language grew 17% in nodes and the compiler 3.5%, the best round of any: one program of twelve modules is
why. The largest program is now `examples/trp/window.oro`, 1,465 nodes.

### 3.2 Precision and performance

- **Provability**: **14,891 of 14,943** operations, **2,155 of 2,468** loops. The 52 left are unchanged; of the loops, one new one is Windows'.
- **1,079 runs, 720 emitted** (1,027 and 698).
- **Compile time and run time**: not judged, the third round. The notes read 1.0 to 1.42× with every core busy. TinyRetroPad 5.7 s.
- **The check**: 22 minutes whole, 17½ of them the compiler step, `cmd/build`'s 1,382 s of tests in one process.

### 3.3 Soundness: the round's findings

| found | how | since |
|---|---|---|
| three false proofs, a fact read of another variable (193–195) | asking what decides each claim | the refinement layer |
| a record read its next version's field (200) | asking where else a random program's law is broken | records, 11-17 |
| two facts' constants added past the word and wrapped | reading Fourier–Motzkin's code | the fragment |
| a C struct's field claimed by nothing: 2³² + 1 at a LONG was 1 | item 2's table | structs, 11-17 |
| what a value's own call wrote in a record lost; concurrent writes of components | random programs | records |
| a table of products' elements owed at no call, a read past the end | 180's program | products |
| an address made by a program: the heap corrupted, a String of any number | TinyRetroPad's notifications | the LLVM layer, 10-27 |
| a message's lParam, sent or kept; a window's class; a search; a block; a once | hamza's question, then the audit | the same |

### 3.4 Process failures

1. **The assessment is six commits late.** The book's 22 arrived in one merge and I had counted mine.
2. **Full checks spent on a test of my own.** One ran for a plant whose meaning the step had moved (`PlantRefUnresolved`); caught by the precheck the next time, read before the check.
3. **Precheck in parallel with itself**: `cmd/build` beside `ir` passed go test's limit and told nothing. It runs alone, in the background.
4. **A step that grew.** hamza asked for nothing of §2.1 on 11-30; from finding 213 the work was four steps, none on the plan. Each was a memory hole, so the rule holds, and items 6 to 8
   have now waited two rounds.

## 4. What is left

**For hamza**: a dialog as a value, its surface (finding 217). Agreed and to build ([set-aside](set-aside-2026-12-01.md)): the guarded choice and `if` in a tail, a search as a
scope, the global heap the target's, FindTextEx's zero.

**Owed**, beside CLAUDE.md's list: the book's findings 300, 301, 302, 303, 305, 306, 307, 308, 309; the members' `_opt_` handles unchecked in Win32's
declarations (only the functions' are).

## 5. The next plan

The rule is unchanged: a wrong answer first; then what a program needs, a linear extension of what is stated over what.

| | item | the need |
|---|---|---|
| 1 | a correct program refused: the book's 308, 301, 302, then 304 (a tail under the guarded choice and `if`) | 308 stands under the dialog's value; 304 is agreed |
| 2 | Win32's agreed four: the search's scope, the global heap, FindTextEx's zero; the dialog as a value, after its surface | crashes a program can still write |
| 3 | the book's 300, 303, 309, 307; 305 and 306 | programs a reader wrote |
| 4 | a cell's `x'` (`cell-prime`), finding 137 | refusals, and one wrong histogram |
| 5 | **the gauntlet's G4 and G3's tally on windows** | two programs of seven, two rounds waited |
| 6 | the run table, then binary search and the merge's `ensure` (ADR 0177) | the sort's claim is not stated |
| 7 | further packages, by golib's method, a program first | the standing goal |
| 8 | the check's `cmd/build`: 1,382 s of tests, what they time | a precheck of 23 minutes is not run |
| Q | T4, item 8's timings, Q1–Q9, the compile time of three rounds | a quiet machine |

### Deliberately not next

- Ownership as a mode for a handle: no program holds one that a scope would not.
- A window of any class.
- The other hosts' declarations read as Windows' were: they have no addresses.

## 6. The one sentence

A type says what a value is and the host asks where it came from; what only the host knows, only the host's declaration may say.
