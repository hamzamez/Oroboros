# Assessment: what reached the verifier, what a λ gives, and log (2026-12-21, early morning)

Taken as the plan set by [assessment-2026-12-21b](assessment-2026-12-21b.md) ends: three commits since 29a46979, four items, all done.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, a verifier's failure is the compiler's | **Done** ([hostmade](../gauntlet/results/hostmade-2026-12-21.md)): a value the host made is refused by the type it made it at, a read of a host's table is such a value; the book's finding 337 and a table given to `go.text` refused in the program's words |
| 2, what a λ gives its host | **Done** ([lambdagives](../gauntlet/results/lambdagives-2026-12-21.md)): its answer is an argument of the host; a stated count is a trip bound |
| 3, the H wall | **Done** ([logurls](../gauntlet/results/logurls-2026-12-21.md)): a variadic method's line read, `log`'s six declared, `flag.oro` checked and two claims past Go's word corrected |
| 4, Go's packages, two programs | **Done**: `urls` (RFC 3986's resolution) and `lc`, level with Go by hand |

## 2. What this round established

- **A check is as good as what it knows of a value**: staging and the verifier asked one question, whether a value's type agrees
  with where it goes, and staging knew the type less often. Two holes were one: what a host made was exempt whatever it made it at,
  and a read of what a host made was not known to be the host's.
- **A count is a trip bound, and an answer an argument**: two rules the λ had of its own were the call's, said once.
- **A file nothing checks holds what nothing checked**: `flag.oro`, never in the hand declarations' check, claimed two results past
  Go's word.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 29a46979 HEAD`: **22.1 → 21.9 : 1**. The compiler 164,066 to 164,129 lines; the language's programs 7,428 to
7,501. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,932 of 6,934 operations, 1,576 of 1,608 loops; the new programs' all proven. Owed ranges 1,480.
- **Host APIs**: 2,144 of Go's 3,121 names declared by hand (2,138); declarable today 3,068.
- **Run time**: `urls` 90–92 ms against Go's 91–92 on 200,000 references; `lc` 21–22 ms against 20–21.

### 3.3 Soundness

No wrong answer found or shipped. Two refusals that had been the verifier's are staging's; two claims of `flag` past Go's word,
which no program had met, corrected.

### 3.4 Process failures

1. **I edited the tree under a running check**, `ir/interval.go`, while the plain check of item 1 ran: its run was void, and a second
   was run on the finished tree. The rule is old; a step in flight is not a reason to break it.
2. **Two tests of mine were wrong before the programs were**: gz's flipped a byte that can fall in a final block's unused bits, and
   urls' expected a reference Go refuses. Each was found by a seed, and each test now states the claim it means.
3. **An edit of mine weakened a test silently**: a note put before the rest of a line turned it into a comment. Caught by reading the
   line back; a test's change is read whole.
4. **A heavy test quoted the old words**: a plain run leaves the tests of two seconds or more to the run from scratch, and one of them
   held chapter 10's refusal as it was; the check from scratch failed on it. It also showed the old rule shadowed by the new, and the
   old went. A step that changes a message greps every test for the text it changes, heavy or not.

### 3.5 Direction

The round was the compiler's checks, two thirds, and the standing goal's programs a third, which asked for nothing of the language.
What the programs needed, they found built; the survey says what is still a wall, and how few: A 8, B 6, C 6, D 5, E 2, F 3, J 2, K 12,
M 2, N 4, O 3, P 12.

## 4. The decisions

None new.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **What reaches the verifier, searched for**: random programs of host calls and their values, each one the verifier refuses and
   staging does not counted, so item 1's two are not the last by assumption. A research step with a time limit.
2. **The survey's K read against what is built**: "a type from a package with no file (time, io/fs, unicode, syscall)", where some of
   those have files.
3. **log's Fatal and Panic**: a variadic statement whose result is ∅ (ADR 0090), the survey's P.
4. **Go's packages, two programs**: a message's headers by `net/mail`, and a codec by `encoding/base32` with its law. hamza may name
   others.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar;
MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a
structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two
numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; what a call leaves as it was of a host's
object, and the two allocations of π's round; the guards' equalities in the numbering and a shared procedure of equality (each
measured); a memo of a library definition's proof across programs; the propagator network; a function the host keeps beyond the call;
the double word's refusal naming the program's operation.

## 6. For hamza

1. **Push**: local main, this round's and the two before; the book has L155 to L160 to read, and finding 337 to close.
2. **A borrow a later call ends** (the survey's C, and `xml.CharData`): the memory model, yours to discuss.
3. **The compile-time accept**: `check -timing -accept` on a machine not in use, owed since 2026-12-19.
4. **The editor's extension**: committed, not published.
