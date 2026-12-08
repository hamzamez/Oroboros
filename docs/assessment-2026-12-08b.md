# Assessment: a constant is its value again, a refusal says what it knows, a map reads what it proves (2026-12-08, the second)

The plan in force was [assessment-2026-12-08](assessment-2026-12-08.md)'s §5. Nine commits have landed since its commit
(ffcb3a22), keystride's included. Every item is done, measured and set down, or begun, so this is the assessment a
plan's end asks for (hamza, 2026-12-08: "do the assessment now so I can read it").

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, a buffer of static contents a static value | by staging, then by SROA | **Measured twice, set down.** Staging's attempt broke 21 tests of the memory model (b36c6134, staticbuf). SROA on the IR was built, byte-identical on the corpus, and kept on the branch `sroa` (c81980e3, sroa). The dialog's template needs three mechanisms none of which is SROA: a loop of static control unrolled with its stores, the size dial off a static call, and a buffer of constants made data. That is 3 KB of one program, so it waits for a program that asks |
| 2, Q, `-timing` on a quiet machine | | **Done** (62e43c3c, timing): no compile slower; 86 faster, the median 0.73×; `big-stein` on windows 63 → 18 s, `pow-big` 33 → 2 s; the table moved on evidence |
| 3, a kept definition whose result is a table (ybc7289) | an ADR amending 0214 | **Done by another route** (08205a8b, ratfold): ybc7289's values were all static, and the evaluator had lost numbers.md §4's fold of ℚ's constants. Restored with strings', the program is five constant lines, compiled in 0.17 s (1.0 s before, Go's 0.32). ADR 0214's owed item waits for a program over numbers its input decides |
| 4, G4 to its C | | **1.11× → 1.04–1.08×** (keystride): the map's probe reads its slot's cells plainly, proven at the stride the compiler passes (a realization staged at its static arguments; `llvm.sdiv` and `llvm.and` stating their meaning by `ensure`), the clamps gone; G3's tally 0.98 → 0.94–0.96× its C |
| 5, `cmd/build`'s test time; Go packages | by a profile of one build first | **Begun** (c387d982, 960618be; keyonce): the slowest test 227 → 124 s, the body memo's key serialized once. The next profile names the analysis taken again after each pass (§5 item 3). Go packages not begun |
| 6, the book's 312 | the agreed design | **Done** (bdbb9bf3, known): a "does not follow" says `known:` the facts in the program's names, connected to the goal, nearest first, at most eight |

## 2. What this round established

- **A closed term is its value, at every sort** (ratfold). Staging folded ℤ's constants (ADR 0156) and nothing of ℚ or Σ\*,
  though numbers.md §4 promised it. Now + − · ÷, the comparisons, `round` (by the rounding's own definition, a value outside
  its set left to the code's refusal), `++` and `string_of` of constants are their values. With ADR 0217 a loop over them runs
  while compiling, so `num.decimal(constant, k)` is a literal. Five tests had used programs of constants to reach run-time
  rules and were given run-time values. One verdict changed by the spec's own rule: a double compared with a decimal
  rounding of constants is a double beside a constant, so it is compared exactly and no longer refused.
- **A refusal is readable again** (known). The facts a linear proof could combine with the goal, the connected component of
  its variables in Γ, are said in the program's names. A representation's bounds, the word's ends and `0 <= len(t)`, are
  left out.
- **A realization is a function of its static arguments** (keystride). Staged at its header, a map's stride 2 + w is an
  unknown and s·slot a product no procedure decides, so the probe was written with clamps. Staged at the constant the
  compiler passes, f(…, w, …) = f_w(…), its arithmetic is linear and its reads are proven. A host operation now states its
  meaning (`ensure r == a / b`), and the prover reads it as a term.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py ffcb3a22 62e43c3c`: **25.0 → 25.1 : 1**, the compiler 133,143 → 133,620 lines (`ir` +255:
the `known:` line, the memo key; `eval` +222: ℚ's and strings' folds, the folded subject). The language's programs are
unchanged at 5,322 lines, the largest still TinyRetroPad's window (224); targets 11,453. keystride's lines (`ir/realize.go`'s
`InstanceAt`, the evaluator's fixed parameters, the probe in `lang.oro`) are after the measured commit. The round's work was
the compiler keeping promises it had stated, so the program side did not move. The standing goal, programs in the language
using Go's packages, did not advance, and it is §5's item 4.

### 3.2 Precision and performance

- **Proofs**, counted once a definition: **5,285 of 5,287** operations and **1,212 of 1,296** loops. The fall from 5,409 is
  ybc7289's 35 operations and 4 loops a target, now computed while compiling. `utf8-widths` computes at run time again.
  The 84 loops left unproven are unchanged.
- **The gauntlet**: G4 on windows 1.11× → 1.04× its C in one build and 1.06–1.08× in the tree's, the C's own time moving
  ±3% with the harness's layout; what is left is the slot count computed at each operation (about 1.3%, not taken). G3's
  tally 0.98–0.99× → 0.94–0.96×.
- **Compile time, judged** (Q): no regression; the median 0.73× and 0.62× in two sweeps; ybc7289 0.17 s.
- **The compiler's tests**: the slowest 227 → 124 s; the compiler step's longest group 14 min 15 s → 9 min 24 s across the
  round's runs (the schedule varies, so this is an observation and no measurement).
- **Code size**: unchanged; TinyRetroPad 33,280 bytes.

### 3.3 Soundness: the round's findings

- **No wrong answer found.**
- **A promise of the specification broken by the rewrite**: numbers.md §4's fold of constants, lost when the evaluator
  replaced the reducer (a cost of compile time and readability, never of an answer). It was found by reading a slow compile
  again before building the ADR the slowness had suggested, which was the round's most useful habit.
- **A message that lost its subject again** (finding 313's kind): the fold made `0.5 + 0.5` "a float literal"; a folded
  constant now keeps the term the program wrote.
- New rules with planted faults: the ℚ and string folds, the folded subject, the `known:` line (two), the realization at its
  static arguments; and on the branch, SROA's.

### 3.4 Process failures

1. **A heredoc ate a Go string's backslashes three times more** (the report test's program, a debug trace, the listing
   test's retry), each caught at the build or by a failed match. A Go string with `\n` is written by the Write tool, never
   through bash. The rule was in memory, and it was not followed until the third time.
2. **A repair script for a debug line removed two of a function's guards** (`prim`'s closed and logic checks); the build
   caught it, and the file was taken from HEAD and the edits applied again. A temporary trace goes in through the same
   script as its removal, or not at all.
3. **`git stash` used once**, in the experiment worktree, against the memory's rule; everything came back.
4. **A wait-loop matched the check's header line**, which begins like its summary line, and reported a sweep finished before
   it began. A wait keys on the summary's own words.
5. **A listing test failed under load twice** (`TestEveryTestedPackageIsChecked`): its `go list ./...` walks a tree whose
   temporary directories other tests make and remove, and this round's three new `cmd/gen` tests made the race likelier. The
   first time it was read as chance and the check simply run again; the second time it was fixed (the listing taken again
   when it sees under ten tested packages). A failure that passes alone is a race until shown otherwise.
6. **A plan item set on a stale measurement, caught before it landed**: the draft's first item, a target's claims decided
   once per target, quoted slowcompiles' 5–13%, measured before claimsonce made them once a compile. Its premise was measured
   again (13.5% of twosum's compile for the realizations' staging whole) and the item set down. A plan item quotes a
   measurement of the tree it is set on.

## 4. What is left

What programs ask: further Go packages (the standing goal, not advanced this round); the
compile time of a function decided whole after each pass (render's instance 15.7 s, 10.5 of it the rung's analysis and the
decision after; twosum's 0.94 s compile on windows spends 23.5% there). What waits for a program: TinyRetroPad's template as data; a kept definition returning a table; `decimal` of a
constant integer.

## 5. The next plan

By the algebra, need and walls (hamza, 2026-12-08), a wrong answer first (none open):

1. **The decision carried across a pass**: the exact incremental decision, the body memo's tabulation kept across the
   representation passes with its keys and records renumbered through each pass. slowcompiles' second attempt showed that
   the analysis reads a statement's context, which is the memo's key. A research note first, with the oracle
   `TestTheDecisionAgainIsTheWholeOne` and its fault from the kept patch (decideagain-2026-12-06.patch). Compiler-internal:
   no surface change, and the decisions stay the whole decision's.
2. **Further Go packages by golib's method**: a program in the language that needs a package, the package's algebra, and
   exactly the declarations it calls, checked against the host.
3. **Q**: `-timing` before the next assessment.

### Deliberately not next

A target's definitions' claims checked by a test and believed by a compile: measured before this plan was set (twosum on
windows, 0.94 s), the realizations' staging with their claims is 13.5% of a compile, and claimsonce-2026-12-06 already decides
them once a compile; a realization staged at a constant (keystride) has claims that hold per constant, which no test decides
ahead for every one a program may use.

TinyRetroPad's template as data (three mechanisms, 3 KB, no program asks); ADR 0214's kept definition returning a table
(no program asks); `decimal` of a constant integer; K(ℕ\*)'s instance memo keyed on the plants that bear on it;
`sort.by`'s `ensure` (waits for `lemma`); G3's two passes fused; ARM, Linux and macOS; concurrency; `float`; formers and the
dialog's form D; a set of tables of a fixed length.

## 6. For hamza

1. **Push**: main passes the full check at its last commit.
2. **The book session** has L65 (three listings changed by the fold, chapter 1's sentence rewritten) and L66 (the `known:`
   line, chapter 18 and finding 312 theirs to close).
3. Nothing waits on you: §5 item 1 is the compiler's own, and changes nothing a program writes, reads, or is refused. It
   comes back to you only if the exact route fails its oracle and the one fast route left could refuse a program accepted
   today.
