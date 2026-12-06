# Assessment: the old compiler deleted (2026-12-06b)

The plan in force was [assessment-2026-12-06](assessment-2026-12-06.md)'s §5, with item 7 added on hamza's word ("put in the
plan list, to be built when the algebra says"). Twenty-one commits have landed since. The assessment is due because the plan
finished: step 5's exit, "the old compiler deleted", is the last step of rewrite-research §6's order. hamza gave the machine
back for the full check and `-timing`.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, the realizations' last gap | then the switch by ADR 0207's gate | **Done** (1822c098, 146ec922; realgap-2026-12-06) |
| 2, `ir`'s tests | onto the evaluator | **Done** (604407b0, d9580226; viagen, irtext) |
| 3, `emit`'s tests | the 37 old-layer files, each rule's witness moved first | **Done** (d974a967 … 6fc9ad4f; emitstaged): eight wrong programs found and fixed on the way |
| 4, the reducer deleted | step 5's exit | **Done** (28eaa1ed 4a, 8d1294b8 4c, a627b3b1 4b and 4d; reducerdel): 46,804 lines deleted |
| 5, `balance.py` counts `eval/` | the balance of the compiler that ships | **Done** (a627b3b1), with `presburger/`; `--before-eval` the old definition |
| 6, 5(c) | proofs counted once per definition | **Not begun**: set aside for hamza (§6) |
| 7, the old layer's two proofs, the evaluator's sort check | when the algebra says | **Done but one part** (a627b3b1; rows-2026-12-06): a row's affine hull; a literal's entries of one sort; a store's value of another sort stays the verifier's |
| Q, `-timing` | on a quiet machine | **Run** (2026-12-06): 0.73× the baseline, six compiles 2.0–4.0× slower, none of them this round's (§3.2) |

## 2. What this round established

- **The evaluator is the whole compiler.** The β/δ reducer, the old type checker, the refinement layer, the old pipeline and the
  old loader's passes are deleted. The cut was driven by what the linker keeps of 14 shipping binaries (every command and every
  script the check runs), so nothing the shipped compiler ran was removed. Emission was byte-identical across the deletion, and
  so were the proof counts.
- **What deleting found**: a spread outside a variadic's list read as its table (`go.text(s...)`), the old loader's rule the
  evaluator never ran; five assertions that could not fail (`ir.LastKept`, empty since `ir.Keep` lost its caller), and a
  threshold read by nothing (`ir.KeepThreshold`, now `eval.OutlineAt`); an inventory that read its words from the reducer's
  switches, and three words of Σ_L it had never listed (`^`, `÷`, `round`).
- **What the evaluator's prover gained**, each from a program the old layer proved and the shipping compiler refused: a bit
  operation a term of its operands; a condition on a claim's way taken whatever it touches, and in the invariant search's slice;
  a table's rows holding the affine hull of their stores (the columns of a table of pairs, an element's relation to its index),
  derived in [rows-research](rows-research.md) as the left kernel of the stored row's map. Each has two planted faults or one.
- **A compile that did not end**: a power's interval cap compared bits·k in int64, which wrapped at `x ^ y` with both in
  0..2^62, and `big.Int.Exp(2⁶², 2⁶²)` ran until memory ran out.
- **ADR 0213**: a range is a static set, erased by staging or refused.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py 8d1294b8 a627b3b1`: by the new definition (core, emit, ir, eval, presburger) **33.0 → 24.5 : 1**,
the compiler 171,606 → 127,166 lines; by the old one (core, emit, ir) 29.9 → 21.3 : 1. `core` 42,422 → 21,993, `emit` 47,898 →
27,802; `ir` 64,972 → 60,980; `eval` 13,399 → 13,476. The language's programs did not grow (5,193 lines; the largest still
TinyRetroPad's window, 224): this round was the compiler's replacement. The balance turned, as the last assessment said it
would, and it turned by deletion, not by programs. The next rounds must turn it by programs.

### 3.2 Precision and performance

- **Proofs**: 15,533 of 15,535 operations and 2,564 of 2,885 loops, per instance, unchanged by every change this round. The new
  rules proved no program of the corpus anything more: they are the old layer's proofs restored, which the corpus had stopped
  asking for when they were lost.
- **Compile time**: `-timing` (calibration 718 ms on one P-core, quiet), against its baseline at ae4f4d5, before the evaluator:
  **0.73×** the baseline's median, 74 compiles faster (big-stein on windows 63 s → 20 s, pow-big 33 s → 2.3 s, big-bits 51 s →
  4.3 s), and six slower, confirmed by a serial pair: twosum on windows 3.95×, find-win 2.96×, horner 2.29×, ybc7289 2.09×,
  wndproc-win 2.05×, tree on the JVM 1.52×. Timed again serially at 28eaa1ed, 8d1294b8 and a627b3b1, none of the six moved this
  round (twosum 1.97 / 2.18 / 2.00 s, the rest equal): they are the evaluator's cost since the switch, which ADR 0207's gate did
  not judge by `-timing`. The table is not accepted; the six are §5's item 2.
- **This round's own changes**: 0.99–1.01× serially on eight programs at each commit (rows-2026-12-06, reducerdel §4c).
- **Code**: byte-identical; `gen` 14.34 → 14.32 MB (the linker had dropped the dead code already).
- **Memory**: full checks peaked 6.4–9.1 GB, inside their budget.

### 3.3 Soundness: the round's findings

- **Wrong programs emitted, fixed** (emitstaged): a loop's candidate over a later loop's result (src[−1] compiled), a loop
  variable of two sorts, a double of no kind, an export's lent ℤ table, an int into `[]bool`, a tuple as a host table's entry,
  `again("x")`, a double beside a string in a literal or a store.
- **Wrong answers**: a decimal at a double rounded silently since 5(d) (7955b7a1).
- **A rule lost and restored**: the spread's (above).
- **Correct programs refused, now proven**: the string guard, a literal at a `where`, the bytes buffer export, the bit
  operations' guards, a loop's count, the rows' two shapes, content through a tuple's exit.
- **Owed, a correct program refused**: a table that holds a 0 on each arm of a `case`, passed to `CreateFileA` after it (∃ over
  a join of the host's `ensure` and a literal), found looking for a second witness (reducerdel §4c).

### 3.4 Process failures

- **Escapes eaten by heredocs, again**, at least six times this round, two of them breaking a file that then failed to build. The
  rule, Write for anything with a backslash, is in my notes and was broken each time by a one-line edit judged too small for it.
  There is no edit too small for it.
- **CRLF from Python on Windows**: three files written with `open(…, 'w')` without `newline=''` failed the endings step twice,
  costing a second full check each time. Every script now writes with `newline=''`, and the tree is swept for CR before a check.
- **Tests that could not fail went unnoticed for two steps**: the `LastKept` assertions were vacuous from the moment `ir.Keep` lost
  its caller (5(e1)). Only the dead-code census found them, by asking what reads `lastKept`. A census of what is unread
  is now part of a deletion, and so is a census of what is read only by tests.
- **Two rules proving one witness**: the condition rule (4c) proved the dialog's path too, and masked `PlantSchemaTableUnseen`. The
  check found it; the witness is now planted under the other fault. A new rule is checked against the faults it may mask, by
  running the planted faults, before the full check.
- **`git stash` used once**, against my notes, early in the round; everything was restored. The notes stand.
- **A restoring tool written too quickly**: it stopped half-way on a one-line function and would have appended duplicates on a
  rerun. It was made idempotent before it was run again.

## 4. What is left

- Of the rewrite: step 3's close (sharing, what remains being the program's own distinct code), step 1's open items (sets as
  data, resolution with lines, a callback writing two buffers), each when a program asks; 5(c) (§6).
- Of this round: a store's value of another sort said by the evaluator (it needs a table's element sort carried from what made
  it); ∃ over a join; the rows' not-built shapes (a decreasing window, two loops in sequence, two tables in step); whether the
  evaluator's relevance is 𝒰's (`core/usage.go`, kept whole).
- The six slower compiles.
- The plan that waited for the rewrite (assessment-2026-12-01 §5), items 2 to 8.

## 5. The next plan

The rule is hamza's: a wrong answer first; then what a program needs, a linear extension of what is stated over what.

| | item | the need |
|---|---|---|
| 1 | ∃ over a join: a table holding a 0 on every arm, at a C-string parameter after the join | a correct program refused, the dialog's shape |
| 2 | the six compiles 2–4× slower than the old compiler, each read by a profile first (twosum on windows 4×) | `-timing`'s review; compile time judged apart |
| 3 | Win32's agreed four: the search's scope, the global heap, FindTextEx's zero; the dialog as a value, after its surface | crashes a program can still write |
| 4 | the book's 300, 303, 309, 307; 305 and 306 | programs a reader wrote |
| 5 | a cell's `x'` (`cell-prime`), finding 137 | refusals, and one wrong histogram |
| 6 | the gauntlet's G4 and G3's tally on windows | two programs of seven, three rounds waited |
| 7 | the run table, then binary search and the merge's `ensure` (ADR 0177) | the sort's claim is not stated |
| 8 | further packages, by golib's method, a program first | the standing goal |
| 9 | the check's `cmd/build`: its longest group 17m50s, what it times | a precheck too long to run |
| Q | 5(c) once hamza decides; the cube's 17 s windows compile by a profile | |

### Deliberately not next

- Any language feature not asked by an item above.
- The rows' further shapes, a store's sort by the evaluator, 𝒰's question: each when a program meets it.
- Step 1's open items and step 3's close, until a program asks.
- The fusion of the representation passes.
- Ownership as a mode for a handle; a window of any class.

## 6. For hamza

- **5(c), how proofs are counted.** stepfive (2026-12-03) measured the five programs whose kept loops are counted at each call and
  concluded "per instance is the evaluator's measure". Assessment-2026-12-04 then planned "the LESS counted once per definition"
  without recording why. The algebra: the count is over the program's operations, the quotient of the staged instances by the
  syntax node each came from, and an operation is proven iff every instance of it is proven (a ∀ over instances). That is the
  program's measure; per instance measures the residual. I recommend per definition: it makes "N of M" a property of what was
  written, the same however often it is inlined. Its cost: every pinned count changes once (`-accept`), and an operation proven
  at four calls and not at a fifth counts unproven, where it counts four of five now. Your choice; nothing waits on it.
- **`core/usage.go`**, the usage homomorphism 𝒰 on core terms, kept whole: it is spec/abstract.md's meaning and tested on its
  own, but no shipping path reads it since the evaluator decides relevance by its own walk. Keep it as the spec's executable
  meaning, or delete it as a path nothing runs?
