# Assessment: the book's findings closed, and a loop run by its own proof (2026-12-08)

The plan in force was [assessment-2026-12-07](assessment-2026-12-07.md)'s §5. Twenty-eight commits have landed since its
commit (8d1645b8), the book session's two included; the plan is finished but item 9 and Q, so this is the assessment a plan's
end asks for, two commits before the count would.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, a map program's compile on windows; G4 and G3 to parity | by a profile first | **Done** (8f4e1c8c; storagecall: 0.40–0.80×); G3's tally **0.98–0.99×** its C (2a3b2543; zerofill); G4 **1.08–1.13×**, classified compiler (upsert) |
| 2, a map as a value | hamza's rule | **Done** (cd15ef7f; mapvalue, ADR 0216), with P3's fix (4bbbc4a1); G3's tally as Go's waits on two things measured (CLAUDE.md) |
| 2b, a join is not commutative | found by the check's own tests | **Done** (e05eb228; evaltests) |
| 3, 5(c) | proofs counted per definition | **Done** (81994268; percount): 15,633 of 15,635 per instance became 5,470 of 5,472 |
| 4, findings 305 and 306 | | **Done** (6782c39c; resultset): the JVM's `int`, LLVM's return `range`; 306's refusal restored, a set of tables of a fixed length waiting on a trigger (hamza, 2026-12-08) |
| 5, the book's 310, 313, 314; 312 when chosen | | **310, 313, 314 done** (e231b900, 1e786fc9, c18a12ca; 9a2e4aa3, d2fa69ba; 3b7bdbe3); 312 hamza's |
| 6, ybc7289's compile | an ADR amending 0214 (agreed) | **Measured, not built** (54e10edb; keepnum): the premise was wrong, a constant argument, a table literal and a string result keep `num` inlined; ordered by the algebra, need and walls (hamza, 2026-12-08) |
| 7, the merge's `ensure`, its run table | | **Done** (bfe82918; runtable): lib/sort's algorithm proven sorted by run tables, erased with the assumptions that alone read them; `sort.by`'s own waits for freq's law by induction |
| 8, the dialog as a value | decided B | **Done** (92d4d27b; dialogvalue): `windows/dialog`, TinyRetroPad's Go To a value encoding to its 96 bytes |
| 9, further Go packages; `cmd/build`'s test time | | **Not begun**: the test time measured only (6,193 s of 11,211 s of weight; one small build 4–6 s, most of it our own compile, a loaded machine's reading) |
| Q, `-timing` at the plan's end | | **Owed**: the machine was in use all day (the check's budget 5–7 GB); the plain check's sweep noted 0.43–0.55× each run, not judged |

Added on the way, each by hamza's word or the algebra's: ADR 0217, a loop whose state stays static run by staging, its run
its proof (hamza: "B, measure it first", then "4, the run as its own proof"; staticloop-research, 5985cdef); the book's
findings 217–220 marked fixed (7c31456d).

## 2. What this round established

- **A loop is run where its values are known** (ADR 0217). Staging was evaluation but for loops; now a loop whose state is
  static at entry and stays so is run up to 4,096 rounds, its value Fᵏ(s₀), and the run is the proof that it ends from s₀,
  where size-change termination would prove it for every entry and refuse what it cannot see. 57 files print constants
  where they ran loops; under `-checked` a loop is code, its trap the run's.
- **The logic never prints, at last in the code** (runtable): a table only the claims read is erased with the assumptions
  that alone read it, and a loop proven to end with nothing left in it after the count. A proof may now use ghost state at
  no cost to the program it proves.
- **The commuting conversion, whole** (choicecase, hosttest): a variant chosen by a test and taken apart at once is the
  test, its payload the arm's, two choices on one test one; a host's result likewise, the guards of a join in scope from its
  arms' mark. 70 and 65 files shorter.
- **A target's module may be a library over the target's own calls** (dialogvalue, after winscope): DialogBoxIndirectParamA
  out of a program's reach, a template encoded from a record.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 8d1645b8 HEAD`: **25.1 → 25.0 : 1**, the compiler 131,203 → 133,143 lines (`eval` +1,128 the
choices' laws, the static loop, the C-string fold, the names; `ir` +702 the erasure, the pruner after the count, the guards'
scope, W6's k-th result; `core` +110 `TLocal`, the said claims); the language's programs 5,228 → 5,322 (msort, the dialog's
bytes, the witnesses), the largest still TinyRetroPad's window (224); targets 11,252 → 11,453 (`windows/dialog`, 190). Flat:
the round's work was the language's meaning (a loop's run, the logic's erasure) and the book's findings, and its new code
in the language is a proof (msort) and a library (the dialog).

### 3.2 Precision and performance

- **Proofs**, counted once a definition since 5(c): **5,409 of 5,411** operations and **1,224 of 1,308** loops. The fall
  from 5,613 is ADR 0217's: the operations of a loop run by staging are computed exactly and are no target's. Three loops
  more are proven, by their run. The 84 left: CLAUDE.md's list.
- **The gauntlet**: its 35 files byte-identical through the round; G3's tally 0.98–0.99× its C (zerofill), G4 1.08–1.13×.
- **Code size**: TinyRetroPad 33,280 → 30,208 bytes (a literal list of C strings a constant) → 33,280 (the Go To encoder at
  run time), the bound held at the last; the static buffer (§5 item 1) takes it back to data.
- **Compile time**: not judged (Q owed). The plain check's sweep read 0.43–0.55× the baseline at every run, the machine in
  use; ybc7289 on windows 1.25–1.36 s serially against Go's 0.32.

### 3.3 Soundness: the round's findings

- **Two wrong answers of the shipping compiler**, each found by a measurement of something else, each fixed first in its own
  commit with its fault: the JVM printer dropped a print whose value an alias folded (`System.out.println` of a constant
  past the word printed nothing; foldeffect), found measuring the static loop; and the evaluator restored a region's state
  only on a normal return, so a ∀ under `||` in an invariant crashed the compile (regionleft), found writing msort.
- **Two correct programs refused**, fixed: a loop from a constant past U on the browser (pairseed), and the C string list's
  message without its subject (cstringconst).
- **A guard hid a defect for a run**: the dialog encoder's first template was 92 bytes, its writes guarded, a length short by
  four; the bytes witness found it, and the encoder now stops where its two passes disagree. A clamp in a program is a
  missing proof (CLAUDE.md), and this one cost a run.
- New rules with planted faults: L4–L6 and the host's test (eight), the join guards' scope, the region's state, the logic's
  erasure (two), the static loop, the pair's seed, the folded effect, the dialog's claims, the names (five).

### 3.4 Process failures

1. **Commits before a passing check, twice**: the research note's, read as passed where the check had ended at its memory
   budget; the book index's, where the check had failed one test. Both prose, both checked after. The check's last line is
   read, not its first passes.
2. **A scratch file at the root of the tree a check read** (dumpform_tmp.go): `go list` saw a third package, and the
   listing test failed. Scratch is the scratchpad's, or the second worktree's.
3. **The check ended at its memory budget six times** while hamza used the machine: its differential built half the
   processors' worth of programs whatever `-jobs` said. Now bounded by `-jobs` (148876c9).
4. **A set-aside's premise unmeasured**: ybc7289's ADR was recommended on a cause (the class past the word) a trace
   refuted the next morning; hamza had agreed to it. A recommendation names its measurement, or says it has none.
5. **A test helper's call to the wrong path**: `runJava` and `buildAndRun` for a JVM target, and a bash heredoc that ate a
   test's `\n`, each caught at its first run.

## 4. What is left

What programs ask: TinyRetroPad's dialog as data (a static buffer); G4's 1.08×; `sort.by`'s own `ensure` (stage 5); a kept
function over tables (ybc7289); further Go packages; the test time. What hamza holds: 312, and push.

## 5. The next plan

By the algebra, need and walls (hamza, 2026-12-08), a wrong answer first:

1. **A buffer whose contents are static is a static value** (ADR 0217's remainder): `var b := array { 0 : … }` with static
   stores a graph, materialized only where a host or a run-time index needs the storage; TinyRetroPad's template back to 96
   bytes of data, and every program writing a literal buffer folded.
2. **Q, `-timing`** on a quiet machine: ADR 0217's and 0214's compile times judged.
3. **A kept definition whose result is a table** (ADR 0214's owed item; keepnum's three causes): ybc7289's compile.
4. **G4 to its C**: the map's realization against a person's tuning (a key's length in its slot, the load factor, the start).
5. **`cmd/build`'s test time**, by a profile of one build first; then further Go packages by golib's method.
6. **The book's 312**, its design agreed (hamza, 2026-12-08: "agree"): a refusal's `known:` facts in the program's names and
   notation, those connected to the failed goal's variables through the facts (the component a linear proof could combine),
   the nearest first, at most eight, with how many were left out.

### Deliberately not next

`sort.by`'s `ensure` (waits for `lemma`); G3's two passes fused; ARM, Linux and macOS; concurrency; `float`; formers and the
dialog's form D; a set of tables of a fixed length (waits for a program).

## 6. For hamza

1. **Push**: main passes the full check at its last commit (5985cdef).
2. Nothing else waits on you.
