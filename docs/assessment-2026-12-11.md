# Assessment: the owed faults, the front end's lines, and a target's first former (2026-12-11)

The plan in force is the one set 2026-12-10 ([assessment-2026-12-10](assessment-2026-12-10.md) §5): item 1's remainder, then
the front end on the trees, a target file as phase 0, the embedded libraries, the targets restated, ρ and ι as data, the
specification in J. hamza, 2026-12-10 and 12-11: "go ahead, keep that order, don't stop", and on the two questions set aside
in the night, "I will let the algebra decide, just follow where it leads". This assessment is due by count: 27 commits since
7cf5a3d5, the assessment the 28th, taken at a natural break rather than at the 30th.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1. the owed faults | each given a witness, or its rule deleted where nothing tells it from its absence | **40 → 8.** Witnessed: SegmentsOverlap (its law moved to the evaluator, where it is decided), SpecComputed, LatentUnread, ClaimResultUndemanded, and earlier 22 more (owedsweep). Deleted with their rules: six weakening rules nothing needed, LentPure (linearity stated twice), ScopeNoJoin (with the IR's `build`), TermClosedCounted (a weakening rule misfiled as unsound). Left: five kept as the only statement of their law, three guarding a kept call's class (§4) |
| 1. the windows32 baseline | run again since 11-20 | **Done** (b9ac1660): 113 of 113 differential cases, its baseline the evaluator's. Its run time owed |
| 1. the check's time | | **The gate retired** (compileonce, the round before), **the census made linear** (6c4ed7d0: 92 s and 60 s → 0.2 s). From scratch 18 min 11 s; the compiler step's tests the bound, owed a reading |
| 2. the front end on the trees | resolution there, names as positions, lines, the evaluator out of the trees | **Resolution on the trees** (96d798c0), equal to the terms' over the corpus, compared at every compile. **Lines** (c6592adb, decided by the algebra, set-aside §2 (b)): 280 of the corpus's 359 refusals say theirs, 3 before. The fused reader (a) only when the encodings change |
| 3. a target file as phase 0 | the ADR, then formers, sets, declarations, the model's record | **ADR 0220** (03d20467). **Step 1** (b3dbace8): a target's former in any module, hkdf and pbkdf2 generic, over SHA3-256 equal to Go. **Step 2 begun** (68e1f545): the loader's 164 refusals censused, 111 reached by nothing |
| Q. `-timing` | on a quiet machine, the store off | **Judged** (99b2e695): at 4 at once, none slower, the median 0.51×; **4 the default** (e4953711, set-aside §1 (a), by the algebra). The table's lock-in, and this round's changes, owed to the next quiet machine |
| 4–7 | | not begun |

## 2. What this round established

- **A reader is necessary for a witness, not sufficient.** A fault read by shipping code can switch off what nothing reads:
  SegmentsOverlap switched a field `Apart` no rule had read since step 5, and ScopeNoJoin guarded `isScope`, true of a
  statement no compile writes. Only the witness relation, a compile that changes under the fault, says a rule decides.
- **A law stated twice is stated once, where it is decided**: the lengths of `alloc`, `build` and `set` (the prover's), insert's
  bound, a result's set, the apartness of two lent parts (the evaluator's), and a lending call's purity, which restated the
  IR's threading of a buffer's versions, B × X → B × R.
- **The IR's operations are the evaluator's codomain.** Of the IR's text over the 744 emitted programs, no `build` or
  `build-map`; the evaluator writes neither. Deleted with every rule over them, 762 lines, emission byte-identical
  (deadscope).
- **A line is an attribute of the annotated algebra**, carried by copying it in each clause of each homomorphism: D, the four
  structural rewrites and `subst`, resolution, `syn`. The clause that mattered was the least visible: `Fn`, closing D's body
  over its binders, rebuilt every node.
- **A target's former is a static function from sets** (ADR 0220 item 4), its applications a free term algebra, equal iff
  their arguments are; no inclusion derived between applications, Go's function types being invariant. And a view's
  threaded receiver: a method whose result is its receiver's sort agrees across `T ⊆ I`, as the receiver does.
- **Two-thirds of the loader's refusals are tested by nothing** (loadercensus): step 2 cannot keep them by moving them; a
  shape error is the static program's one rule, a check of meaning is witnessed first.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 7cf5a3d5 HEAD`: **25.3 → 25.4 : 1**.
- The compiler 134,730 → 135,101 lines: `core` +815 (the trees' lines, resolution on them), `ir` −622 (the scope deleted),
  `eval` +146 (lines, the gate's reader), `emit` +32.
- Its tests 29,937 → 30,308.
- The language's own programs unchanged at 5,322; the acceptance programs 3,195 → 3,205; the targets 12,516 → 12,535.

A round of the compiler's own state: deletions paid for the front end's lines, and no program grew.

### 3.2 Precision and performance

- **Proofs**, once a definition: **5,290 of 5,292** operations (5,285 of 5,287 before, owedsweep's accepts: fnv's two, pe's
  three) and **1,212 of 1,296** loops.
- **Compile time**: `-timing` judged the tree of 99b2e695 at 0.51×, none slower. This round's lines (one branch an evaluated
  node) and formers are unjudged; the plain check's notes ranged 1.14–1.85× on one compiler, the machine's load.
- **The gauntlet**: not run; emission byte-identical at every commit but the lines' accept, which changed refusal texts only.
- **Code size**: unchanged.

### 3.3 Soundness: the round's findings

**Wrong answers**: none found.

**Wrong texts, found before a commit**: windows' refusals named the entry's wrapper, `#run, line 8:`, where they named `main`,
the renaming a prefix test the line broke (lines §What failed first).

**The checks of the checks**:
- SegmentsOverlap and ScopeNoJoin: faults read and deciding nothing (§2);
- TermClosedCounted filed as unsound: its loss counted and trapped more, a weakening; the owed list had classified each fault
  by its comment, not by the direction of its loss;
- 111 of the loader's 164 refusals reached by nothing;
- the IR's text carried two operations no compile writes, kept by three hand-written tests.

### 3.4 Process failures

1. **A check started with a shell `&` inside an ordinary call died with its shell, and I said it was still running.** hamza
   found nothing running two and a half hours later. A background job is the tool's tracked one, and its process is confirmed
   before saying it runs (memory: background-jobs-are-tracked).
2. **Comparisons whose method was wrong, three, each caught before it was used**: a `wrote a.ll` line counted as a difference
   (48 false), a java output's class name from its file (176 false), and a coverage build that wrote no counters, not
   diagnosed but replaced by the corpus's texts.
3. **An accept refused for tests pinning the old texts**, one full check spent: a change to every refusal's text is searched for
   in the tests' expectations before the accept runs.
4. **An exemption written into another file's entry** of the hand check's table; the test said so.
5. **A probe built on a program that did not reach the rule** (a kept call's purity: `inc` inlined, `bump` inlined) before the
   rule's reachability was read from the code; the third probe read it first.

## 4. What is left

**Item 1's remainder, 8 faults.** Five are the only statement of their law and owed a program: UnitIsArgument, StmtValueApart,
CStmtUnconverted, FnRegionUnworded, TableInvariant. Three guard one law, a value's class agreeing across a kept call
(ADR 0214): NumeralOnFixedLimbs, WidthAtKeptCall, WidthConflictUnseen; ADR 0214's keeping requires its calls of one class,
which may imply all three, owed as a proof or a program each.

**ADR 0220 step 2**: the 56 checks of meaning each witnessed by a planted target fragment or shown dead; then the set forms at
phase 0, then declarations, then the model's record.

**The front end's rest**: a refusal made on the IR says no line (16 of the corpus's refusals); `CheckDefs`'s says none.

**What waits for a quiet machine**: `-timing` of this round's tree, and `-timing -accept` of the 114 faster compiles; windows32's
run time.

**What waits for a program**: settypes step 2 (its target half begun: `func() H` was such a set); a static argument inferred
(Go infers H); the set-down gaps of 12-09.

## 5. The next plan

The plan in force continues in its order:

1. **ADR 0220, steps 2–4**: the 56 checks witnessed or shown dead, the 53 reached refusals' texts kept; the set forms, then the
   declarations, then the model's record as phase 0's values, byte-identical (ADR 0207's gate).
2. The five embedded libraries into the targets as D_T.
3. Every declared target brought to the new state, Go, JavaScript and the JVM stating their realizations.
4. ρ and ι as each target's data.
5. The specification in J.
6. Item 1's eight, beside the above: the three kept-call faults by a proof from ADR 0214's one class, the five by programs.

Q: `-timing` on a quiet machine, then its accept; the compiler step's heaviest tests read.

### Deliberately not next

Go's packages (until the targets are restated, hamza 2026-12-10); the fused reader (until the encodings are decided to change);
a refusal's line on the IR; a static argument inferred; settypes step 2; P2 relaxed; the parameters' conversions in templates;
Houdini's variable-grained cone; a target's claims checked by a test; TinyRetroPad's template as data; a kept definition
returning a table; `sort.by`'s `ensure`; G3's two passes fused; ARM, Linux and macOS; concurrency; `float`.

## 6. For hamza

1. **Both set-aside questions taken by the algebra**, as you said: `-timing` at four at once (set-aside §1 (a)); the line carried
   through D and `syn` (§2 (b)), the fused reader only with the encodings.
2. **Q** needs a quiet machine: `-timing`, then `-timing -accept` for the 114 faster compiles. Say when.
3. **Push**: main passes the full check at its last commit.
4. **The book session** has L73–L75: every refusal's line (90 lines in 21 chapters edited, the compiler's text only), and a
   target's former (chapter 20 §20.7, one paragraph and a checked block).
