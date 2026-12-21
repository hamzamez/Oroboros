# Assessment: what the survey said and what was so (2026-12-21, night)

Taken as the plan set this morning by [assessment-2026-12-21](assessment-2026-12-21.md) ends: two commits since d0ff205a, a short plan of three
items, all done.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, a refusal names the program | **Done** ([programnames](../gauntlet/results/programnames-2026-12-21.md)): the printer's namespace inverted once where a refusal leaves `eval.Compile`, and, found by item 2, where `build`'s printers verify the IR after `eval.Run`; a name said twice in a row once; 175 + 8 of the book's quoted lines |
| 2, the survey's walls read | **Done** ([surveywalls](../gauntlet/results/surveywalls-2026-12-21.md)): A was 27, 19 of them not behind it; 7 declared; A is 8 and three named walls; H relabeled, its cause the declarations' checker |
| 3, Go's packages, two programs | **Done** ([gztar](../gauntlet/results/gztar-2026-12-21.md)): `gz` and `tarc`, level with Go by hand, nothing of the language needed |

## 2. What this round established

- **Declaring is the test of a claim that something is declarable.** The survey's "not built" was false for 19 names, and the first seven
  declared found four faults no program had met: the two counts a refusal offers were refused, a Go λ answering nothing printed broken
  Go, and the `ordered` check never found a method's evidence. A path nothing runs is a path nothing checks, again.
- **The evidence corrected me as it should.** I declared four callbacks `ordered` from reading their source; the markers file, read
  off their documentation, said three are not stated, and the check refused my claim. The host's promise is its documentation's, not
  its code's (ADR 0143).
- **A name has one map between two namespaces, and its inverse belongs where a message leaves.** Three exits of the compiler said the
  printer's names, each patched by its command or not at all.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py d0ff205a HEAD`: **22.4 → 22.1 : 1**. The compiler 163,929 to 164,066 lines, the tests +51; the language's
programs 7,311 to 7,428. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,922 of 6,924 operations, 1,573 of 1,605 loops, unchanged (the two programs have no integer operation of their own).
  Owed ranges 1,483 to 1,479.
- **Host APIs**: 2,138 of 3,121 of Go's names declared by hand (2,130); declarable today 3,049 (3,040).
- **Run time**: `gz` 119–122 ms against Go's 120–122, `gz -d` 131–136 against 128–129, `tarc` 279–282 against 280–287.

### 3.3 Soundness

No wrong answer found or shipped. Four faults of the compiler and its checks, each refusing or failing to build a right program, each
fixed with a planted fault: a literal count and a count with no top refused; a λ answering () on Go; `Run`'s renaming of a message's
head alone; and the `ordered` check keyed by a module's path.

### 3.4 Process failures

1. **A plain run reused a check from scratch's verdicts under `-accept`**: `check -full -accept` reused the last run's verdicts, so the
   run I took for one from scratch left 466 heavy tests out, and I nearly merged on it. An accept and a check from scratch are two runs.
2. **A test of mine passed vacuously**: `-run TestLoad` matched no test, and `ok` was read as a pass. A test run names the test it ran.
3. **Declarations claimed beyond their evidence** (§2): caught by the check written for exactly that.

### 3.5 Direction

The programs were a third of the round and asked nothing of the language; the survey and the names were the rest. Four findings wait,
each a program's: a λ's answer to the host is an argument of the host, and a count of one bounds what the λ writes.

## 4. The decisions

None new: every change followed ADR 0143, 0046 and 0259.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **A verifier's failure that reaches the user is the compiler's**: a table given where a host's `bytestring` is wanted fails W5 where
   staging should refuse it, as `utf8_encode` of `os.Args` did (the book's finding 337): one cause, found and fixed once.
2. **What a λ gives its host, and what its count says**: its answer is an argument of the host, so a literal is the host's string there
   as at a call; and `calls 1` bounds a cell the λ writes, its effect applied once and not widened.
3. **The H wall**: the declarations' check of a variadic in a module that holds ordinary names, so `log`'s Print, Printf and Println are
   declared; and `flag.oro` in the hand declarations' check.
4. **Go's packages, two programs**: one using `log`'s Printf, and one over `net/url`'s parse. hamza may name others.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar;
MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a
structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two
numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; what a call leaves as it was of a host's
object, and the two allocations of π's round; the guards' equalities in the numbering and a shared procedure of equality (each
measured); a memo of a library definition's proof across programs; the propagator network. And now: a function the host keeps beyond the
call (the survey's A, tiers 2 and 3); the double word's refusal naming the program's operation, until a second program meets it.

## 6. For hamza

1. **Push**: local main, this round's and the last's commits; the book has L155 to L158 to read.
2. **A borrow a later call ends** (the survey's C, and `xml.CharData`): the memory model, yours to discuss.
3. **The compile-time accept**: `check -timing -accept` on a machine not in use, owed since 2026-12-19.
4. **The editor's extension**: committed, not published.
