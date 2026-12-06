# Assessment: the evaluator is the compiler, and what the old reducer still holds (2026-12-06)

The plan in force was [assessment-2026-12-04](assessment-2026-12-04.md)'s §5. Twenty-seven commits have landed since. This
assessment comes due by count, written during hamza's night; his instruction is "Carry on, I'll review later". So its plan
starts at once, and any real choice between designs is set aside for him in §6.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, 5(d)'s switch | tests by the evaluator, the switch, regenerations, the baseline | **Done** (ada09134, hamza: "Accept and commit"): `cmd/gen` and `cmd/build` stage by the evaluator; the gauntlet's 23 files and the book's 247 blocks regenerated; the baseline accepted by ADR 0207's gate |
| 2, U ↪ ℤ | the inclusion on every target holding U | **Done** (a6dc5b9c, `big-of-u64`) |
| 3, 5(e1) | the old program path deleted | **Done** (0b994039): every test unpinned and judged; two wrong answers found by it, fixed |
| 4, 5(e2)'s remainder | `render`, the realizations, the switches on | **Mostly done**: K(ℕ\*)'s and the limbs' instances by the evaluator by default (49d0e773); `oro` by the evaluator (ADR 0212, d2b21b52); the realizations built behind a switch (7231bb08), one gap left; the reducer itself not yet deleted |
| 5, 5(c) | the LESS counted once per definition | **Not begun** |
| 6, `balance.py` counts `eval/` | the balance of the compiler that ships | **Not begun** |
| Q, `-timing` | on a quiet machine | **Not run** |

## 2. What this round established

**2.1 The old compiler's tests were a test of the evaluator.** 5(d)(i) and e1 ran 1,312 tests of the commands by the evaluator.
Every pinned test was judged. Each difference was a gap closed with its witness, or a restatement with its reason. Unpinning them
found two wrong answers the evaluator had compiled:
- a cell's left value unclaimed;
- one slot shared by every run of a kept callback.

It also found a soundness rule the evaluator lacked: a table handed on to a host that may keep it (ADR 0191, 7f11b2f4).

**2.2 The book's normal forms were a test of the evaluator's laws.** ADR 0212 printed the evaluator's residual where the old
reducer's had been. The book's 145 `oro` blocks then showed, block by block, what the evaluator decided less than the reducer:
- the laws of a Boolean choice (a condition known in its arms; `if c { true } else { false }` is c; one arm twice is that arm);
- the commuting conversions of a choice (an application distributes over it; a discarded choice is its arms' effects);
- ADR 0114's fold, between pure terms only.

Two of these were correct programs the compiler had refused since the switch. Each is now the compiler's, with its fault. 131 of
142 blocks print as before, and each of the other eleven is the evaluator's honest answer.

**2.3 A theory is no program.** A theory's instance (K(ℕ\*), the limbs, a realization) went through an entry point's rules, and
each rule was wrong there:
- an `Array(Int)` from outside a table of ℤ (ADR 0189 item 3): the limbs' W5;
- a lent buffer frozen on the way out: a string map's W7;
- its module loaded on no library path: equality's terms.

An instance has no host, only the plan, which hands it the representation's own carrier. Stated once (`Program.theory`), the
three are one rule.

**2.4 What the dead code is.** The old reducer is 10,941 lines (`core/reduce.go`, `cell.go`, `place.go`, `work.go`). The linker's
symbols, with inlining off, show what the commands reach. Only one reader outside `core` is alive on the compiler's path: the
realizations' default. The rest of the old pipeline is reached only from tests: `core.Normalize` from 52 test files (37 in
`emit`, 15 in `ir`, one per printer) and `ir.Entry` from 39. Deleting the reducer is therefore mostly moving or retiring those
tests, not deleting code.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py 82a95a94 HEAD`: overall **30.6 : 1** (30.4). The old compiler grew 1,381 lines, `ir` almost all of
it. The script still counts no `eval/`, which grew 7,634 → 10,101 lines and its tests 2,372 → 2,793; the commands' tests shrank
by 1,868 lines net (e1). The language's programs did not grow: this round was the compiler's replacement, as step 5 is. The
balance turns at the reducer's deletion, and the script must count `eval/` before then (item 5).

### 3.2 Precision and performance

- **Proofs**, per instance since the switch: 17,770 of 17,772 operations and 2,564 of 2,885 loops, unchanged by every change this
  round but the switch itself.
- **Code**: the three laws of a choice made five texts smaller (`|| false` gone, a join in TinyRetroPad). With the switch on, the
  realizations by the evaluator are 121,552 lines fewer, stein's binary −5%, no binary larger.
- **Run time**: the theories by the evaluator measured on two programs written to loop them, 20000! and fib(100000): 0.999× and
  1.006×, pinned.
- **Compile time**: noted only. The plain checks read 1.04–1.19×; `-timing` is owed. The cube's windows compile is 17 s against
  Go's 0.16 s, owed to K(ℕ\*)'s instances.
- **Memory**: full checks peaked 7–8.5 GB. Four stopped on their memory budget when the machine had less free memory; one of
  those was my own forgotten probe (§3.4).

### 3.3 Soundness: the round's findings

- **Wrong answers, the evaluator's, fixed**: a cell left with a value outside its set; a kept callback's `var` shared by every
  run.
- **A soundness rule the evaluator lacked**: a use of a table after a call that may keep it (ADR 0191); ADR 0114's fold (no
  compiled program affected).
- **Correct programs refused, fixed**: a word's cube printed on windows (a one-pass product dropped its other operand's
  widening); `(if c { f } else { g })(7)` and a one-armed `if` as a statement (since the switch); the limbs' instances by the
  evaluator (W5); a string map's insert and equality's terms by staged realizations.
- **A message false as written**: "elements are [0, 0]" for an unset fact, now "have no fact".

### 3.4 Process failures

- **A harness measuring the wrong thing**: the run limit of a program a test builds started before its build, so a 50 s compile
  under load spent the run's two minutes (stein on windows, twice). Fixed, with its fault. A limit is the thing's own, from when
  it starts.
- **A background probe forgotten for 47 minutes**, holding memory while two full checks stopped on their budget; hamza saw it in
  the task pane. A command moved to the background is stopped once its answer is no longer needed, and a small question is
  answered by reading the source (memory updated).
- **Escapes eaten by heredocs**, again, six times. The rule (Write for anything with a backslash) is in memory and was not
  followed. The scripts now go through Write.
- **An exit status read from a pipe**: a check's `| sed` reported 0, and a `grep -c` returning 0 stopped an `&&` chain before the
  check began. A check's status is read from its own log's summary.
- **A census that saw only what `./...` builds**: the linker's symbols say what the commands reach, but 28 scripts are
  `//go:build ignore`, run by `go run`, and one cut function (`ir.CheckFile`) was the differential's own reader. The check's
  differential failed to build, and the function was restored. A dead-code census reads every program that runs, the scripts
  included.
- **An experiment run to its limit, and stopped there**: the realizations' last gap was given 45 minutes; it moved one wall
  (the copy's size, by the `where`'s πs) and met another (its elements). It was reverted and recorded rather than forced.

## 4. What is left

- **The realizations' last gap**: with them on, the fixed limbs' five cases are refused. `lang.ascii_of`'s copy, nested in
  `lang.render`, loses its parameter's declared element set. The `where`'s πs at a theory instance's head decide the copy's size;
  its elements are the next probe.
- **The reducer's deletion**: the realizations' default first; then the 52 test files moved onto the evaluator (`ir`'s from
  outside the package, `ir_test` importing `eval`) or retired with the old layer they test, each rule they witness given a
  witness on the evaluator's path first (the 277 of e1's list); then `core/reduce.go`, `cell.go`, `place.go`, `work.go`, and
  `emit`'s old type checker and refinement layer; `env.CheckProgram` moved out of `reduce.go` first.
- **5(c)**, `balance.py` and `eval/`, `-timing`, the cube's compile time, stein's +1.8% from the theories, L3 over arms with πs.

## 5. The next plan

In hamza's order: a wrong answer first, then what a program needs, then the rewrite's (5(e) before 5(c)):

1. **The realizations' last gap**, then the switch on by ADR 0207's gate: the differential, the binaries' sizes (measured), and
   the run time of `wc`, `cmp` and `count`, which a benchmark covers.
2. **`ir`'s tests onto the evaluator**: the 15 test files that build IR by `core.Normalize` and `Lower` moved to `ir_test`, where
   they can stage by the evaluator; any test of the old lowering alone retired with its reason.
3. **`emit`'s tests**: the 37 that drive the old type checker and refinement layer. Each rule they witness gets a witness on the
   evaluator's path first (e1's unwitnessed list); then the test is retired with the layer.
4. **The reducer deleted**: `CheckProgram` moved, then `core/reduce.go`, `cell.go`, `place.go`, `work.go` and `emit`'s old layers.
   Step 5's exit, "the old compiler deleted".
5. **`balance.py` counts `eval/`**, and the balance read again after the deletion.
6. **5(c)**: the LESS counted once per definition.

Q. **For a quiet machine**: `-timing` on this round's tree; the cube's 17 s compile on windows read by a profile.

### Deliberately not next

- Any language feature (no feature before step 3's close was the rule; step 5 is the old compiler's end).
- The fusion of the representation passes.
- Compile-time optimization of the evaluator, until `-timing` judges it.
- L3 over arms with π-parameters, until a program asks.
- The book's prose: the book session's (exchange L37, L38).

## 6. For hamza

Nothing waits on a decision. Two things to look at when you review:
- **§5.9 of the book**: `if c { shout(1) }` as a function's *value* is now refused (a number or nothing), and the block no
  longer shows `then_more`. The book session was told (L38).
- **The test moves of items 2 and 3** retire tests of the old layers. Each retirement is listed in its result with the rule it
  witnessed and the witness that replaces it.
