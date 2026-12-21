# Assessment: two wrong turns of the compiler, the survey's K and P, and two programs (2026-12-21, afternoon)

Taken as the plan set by [assessment-2026-12-21c](assessment-2026-12-21c.md) ends: fifteen commits since 21408e60, its three items
done, and four faults of the compiler found on the way, one a wrong answer.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, the survey's K read against what is built | **Done** ([surveyk](../gauntlet/results/surveyk-2026-12-21.md)): 8 names declared and run; a Go template imports each package it names; flag's *Var family relabeled Q, memory lent until a later call |
| 2, log's Fatal and Panic | **Done** ([logfatal](../gauntlet/results/logfatal-2026-12-21.md)): twelve functions into ∅, run on their three paths |
| 3, Go's packages, two programs | **Done, the law owed**: [mailhdr](../gauntlet/results/mailhdr-2026-12-21.md) (net/mail, String ∘ Parse idempotent) and [b32](../gauntlet/results/b32-2026-12-21.md) (encoding/base32 as a stream, D ∘ E = id tested); the law in the language stopped at its time limit on two faults of the claims' prover |

Found and fixed on the way, ahead of the plan by its rule:

| what | where |
|---|---|
| **a wrong answer**: x − y + b answered 2⁶⁴ + b, a residue's conversion read as the identity | [residuerelate](../gauntlet/results/residuerelate-2026-12-21.md) |
| a correct program refused on windows (W5): an erased ascription lost its range | [erasedthe](../gauntlet/results/erasedthe-2026-12-21.md) |
| the book's findings 339 and 340: a numeral in a claim a symbol, a claim's arithmetic unmoded | [logicrat](../gauntlet/results/logicrat-2026-12-21.md) |

## 2. What this round established

- **A premise kept by one pass is read by another**: the relational analysis read `u64-of` as the identity because the words pass
  places it only where the integer is in S; the demand's rewrite places it over a residue. The same species as an ascription erased
  in IR_P: what one stage knew (x ∈ R) was dropped by the next. Each fix says where the premise holds, and nothing wider.
- **Staging is a homomorphism in the logic as in the code**: constants of ℚ folded in the computation and not in a claim made 1000.0 a
  symbol. One rule had two homes, and only one was written.
- **A survey's label is still a claim**: K was false for 8 of 12 names, and L, "work", false for 16 names the host keeps a cell of.
- **The claims' prover has a shape it fails on that a program meets**: an invariant ∀ over a conjunction of eight letters a group, kept
  when split. A law of the logic (miniscoping) the prover does not apply where it builds these ∀s.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 21408e60 HEAD`: **21.9 → 21.7 : 1**. The compiler 164,129 to 164,453 lines; the language's programs 7,501 to
7,576. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,937 of 6,939 operations, 1,577 of 1,609 loops; every operation of the new programs proven. Owed ranges 1,476 → 1,447,
  the ceiling lowered with them.
- **Host APIs**: 2,166 of Go's 3,121 names declared by hand (2,144); the survey's K 12 → 0, P 12 → 0, Q 16 new.
- **Run time**: windows gains `nuw` on adds in eight files and a narrower parameter range in one; not measured, no instruction added.
  The new programs are Go's packages' streams, measured by nothing.

### 3.3 Soundness

**One wrong answer, fixed**: present since the demand (ADR 0257), found by a random test's fresh seed in a plain check, on Go and
windows. Its cause is recorded in wrong-answers.md, its test plants the conversion read through and sees it. No claim was proven false
otherwise: a claim on a dynamic decimal was checked and is decided by the computation's comparison, soundly.

### 3.4 Process failures

1. **A test that could not see its fault**: TestAClaimFoldsItsNumerals called its function at constants, so the loop ran by staging and
   no assumption reached the IR; the planted fault passed. Found because the planted half is asserted; the argument is now dynamic.
2. **A rule first stated wider than it holds, twice**: the erased ascription's range was met everywhere, then in its region over a
   choice; the IR's judge denied 21 ranges each time. The judge is the check that caught it, as it should; the rule's scope was not
   derived before it was written.
3. **The law's library written before its prover was probed**: an eight-letter invariant was the first thing to try on a reduction,
   minutes; the library took an hour first. The time limit held.
4. **Steps merged one at a time this morning**, each with three checks: hamza asked why, and the cadence is now a batch and one check
   from scratch (CLAUDE.md).

### 3.5 Direction

The round was the compiler's faults, a third, and the standing goal, two thirds: 22 names and two programs, which asked of the language
only what was built, but for two printer and checker rules. The survey's walls now: A 8, B 10, C 6, D 5, E 2, F 4, J 2, M 2, N 4, O 3, Q 16.
Several are down by what was built and not yet declared (C's ReadLine, D's Append and Encode, F's Fd, J's two, N mislabeled).

## 4. The decisions

None new.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **The claims' prover's two faults** (b32-2026-12-21): a loop's invariant ∀ over a conjunction not kept where its split is, and a full
   group's `ensure` not established after the last group's writes follow the loop; then lib/base32 with its law proven, as lib/base64's.
2. **The survey's walls that are down, read against what is built**: C's ReadLine, D's binary.Append and Encode, F's File.Fd and NewFile,
   J's CopyBuffer and Scanner.Buffer, and N, which the survey misreads (hkdf and pbkdf2 are declared generic).
3. **Go's packages, two programs**: a TOTP code (RFC 6238) by crypto/hmac, crypto/sha1, encoding/base32 and encoding/binary, its RFC's
   vectors; and one more of a package declared and run by no program. hamza may name others.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar;
MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a
structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two
numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; what a call leaves as it was of a host's
object, and the two allocations of π's round; the guards' equalities in the numbering and a shared procedure of equality (each
measured); a memo of a library definition's proof across programs; the propagator network; a function the host keeps beyond the call;
the double word's refusal naming the program's operation; N's arithmetic in a claim as the logic's ℚ, until a program's claim needs it;
flag's *Var family, memory lent until a later call, with the survey's C.

## 6. For hamza

1. **Push**: local main after this batch's merge.
2. **A borrow a later call ends** (the survey's C, and now Q, flag's *Var keeping the program's cell until Parse): the memory model,
   yours to discuss.
3. **The compile-time accept**: `check -timing -accept`, about an hour and a half of a quiet machine, owed since 2026-12-19.
4. **The editor's extension**: committed, not published.
