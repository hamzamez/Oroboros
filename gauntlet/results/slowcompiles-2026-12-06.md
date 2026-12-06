# The six slower compiles, read by a profile (assessment-2026-12-06b §5 item 2)

Date: 2026-12-06. `-timing` (quiet, calibration 718 ms) found six compiles slower than its baseline at ae4f4d5, the old
compiler's, by a serial pair: twosum on windows 3.95×, find-win 2.96×, horner 2.29×, ybc7289 2.09×, wndproc-win 2.05×, tree on
the JVM 1.52×. None moved this round (28eaa1ed, 8d1294b8, a627b3b1 serially equal). Each was profiled (`gen -cpuprofile`).

## What the profiles say

| program | compile | the decision after the rung (`afterRung`) | of it, the interval analysis | the realizations (`RealizeOps`) | the claims' prover (`Prove`) |
|---|---|---|---|---|---|
| twosum, windows | 2.0 s | 53% | 51% | 18% | 2% |
| find-win, windows | 0.94 s | 52% | 48% | 22% | 2% |
| horner, windows | 0.61 s | 53% | 43% | 26% | 5% |
| wndproc-win, windows | 0.55 s | 46% | 37% | 22% | 5% |
| ybc7289, windows | 1.25 s | 52% | 47% | 17% | 1% |
| tree, the JVM | 2.1 s | 5% | 11% | – | 61% |

Two causes, not one.

**The windows five: the program decided again after every pass.** `afterRung` takes the decision (the whole interval analysis)
again after each representation pass and each realization round: the words, the pairs, the double word, the maps, `mod`, every
round of the target's interpretation ι. Counted with a temporary counter on twosum: 184 decisions in one compile, the program's
own function 10 times (28,461 values decided in all, the largest 5,223), and the target's definitions it uses (`lang.map-find`,
`llvm/os.class`, …) 9 times each. The old compiler ran the same passes, but kept a program's definitions as functions on windows
(ADR 0113), each decided apart and small; the evaluator inlines them and outlines after IR_P, so each of the ten decisions is of
the whole program.

What the algebra says of it: the passes after the decision change no value's fact (ADR 0210: legality is decided before ρ
chooses; rhotrace: one choice from one set of facts), so a decision taken again only decides what a pass inserted, an instance's
operations under its site's facts. The ten whole decisions are the price of the passes run apart. That is the passes' fusion,
decided at step 4 not to be built (hamza, 2026-12-03: "(a) for step 4": the passes commuting, their fusion not built). Building
it now reopens that decision: set before hamza.

**The target's claims decided by every compile.** A target definition's claims are decided under its header's sets, so they are
a function of the target alone, the same theorem for every program that uses it. ADR 0035 checks a compiler library once, on
every target it serves; the evaluator decides them per compile, for the definitions a program uses, nine times each. Measured by
skipping them (a temporary build): twosum 2.01 → 1.90 s, horner 0.62 → 0.54 s, find-win 0.96 → 0.87 s, 5–13%. Owed: the claims
of a target's definitions checked once per target by a test, as the theories are (`TestTheTheoriesAreCheckedOnceOnTheirTargets`),
and not by a compile; it needs every target definition loaded, which no compile does.

**tree on the JVM: the claims' prover.** 61% of its 2.1 s is `Prove`, the claims' decision; six decisions in all. Not read
further yet: the next reading is which claim's query is large, by `ProveWhy` on it.

## Paid and bought

Nothing built. Measured: six profiles, two temporary builds (a decision counter, the target's claims skipped), both reverted.

## The passes' fusion, first attempt: a body's table kept across decisions (reverted)

hamza reopened the passes' fusion the same day ("go ahead reopen it. follow the algebra where it leads"). The derivation: a pass
changes no fact of a value it does not make (ADR 0210), so the decision taken again after it differs from the last only at what
it inserted. The analysis already tabulates a loop body's transformer F_B within one decision (bodymemo-2026-11-28), keyed on its
cone; a body no pass rewrote is the same F_B, so its table can outlive the decision, kept on the function and used again where a
signature of what F_B is a function of besides its argument is unchanged (the body's text with its own value numbers and types,
the addresses its records name, the function's thresholds and constants).

Built and measured, then reverted:
- **Exact**: the emitted text of the eight programs measured was byte-identical (tree on the JVM compared under one file name,
  its class named after the file).
- **No faster: 1.04–1.13× slower** (twosum 1.95 → 2.07 s, ybc7289 1.23 → 1.39 s, freq on Go 2.67 → 2.91 s; tree 0.97×).
- **Why**: of 460 tables asked for in twosum's compile, 60 were the kept ones. The passes rebuild the regions they touch and
  most touch every region, so a loop statement has a new address after nearly every pass, and the records name addresses (an
  inner loop's trips, an exit's region, a call's statement). Kept by address, the table rarely matches; kept by content, every
  record would be remapped by position at each use, and the signature alone (the body printed) cost 4–13% of the compile.
- **What it shows**: the decisions after the rung are about half of these compiles, so no reuse within them can bring a 4×
  compile back. The old compiler was fast here for another reason: it kept a program's definitions as functions on windows
  (ADR 0113), each decided apart and small, where the evaluator inlines them and outlines only after IR_P (step 3, `ir/outline.go`),
  so every decision after the rung is of the whole program.

What the algebra says next: the passes' fusion is the factoring done before the passes, not a memo inside them. A definition's
call outlined before the representation passes is decided once, under the join of its calls' facts, and each pass rewrites it
once; ADR 0102 (factoring never changes a verdict) keeps the program's verdicts, P4's net inlining an instance whose arguments
leave its parameters' sets, as ADR 0113's did. That is step 3's close moved ahead of the rung: a research note first, with the
measure of what the old compiler's kept functions cost and bought (its decisions per function, the emitted size), then the build.

## Second attempt: the decision taken again evaluates what may have changed (reverted, kept as a patch)

The derivation: a value's fact can change after a pass only if what computes it changed. So a decision taken again keeps the
last decision's fact for a statement whose results the last decision met, whose text is the same, whose operands are the same
values and none of them changed, and whose evaluation wrote nothing the walk carries besides facts (a cell's held value, a
buffer a host wrote, the zone, a lent buffer, a callback's call); it evaluates everything else, a value whose fact now differs
being dirty, so what reads it is evaluated again (incremental dataflow). Two findings on the way:
- **Every pass renumbers** (`RealizeOps` through `inlinePlan`, `SelectWordsOnImage`, `eraseThe` call `Canonicalize`), so no
  value's number survives one; a renumbering is a bijection on what remains, and the last decision's facts were carried through it.
- **A kept fact is sound**: the same statement over the same values computes the same value, and the last decision proved it.

Measured: twosum 1.93 → 1.38 s (0.72×), find-win 0.81×, ybc7289 0.81×, wndproc-win 0.85×, horner 0.90×, roundtrip 0.92×; tree on
the JVM and freq on Go unchanged; the eight programs' text byte-identical. But the oracle, every decision taken again compared
with the whole decision taken beside it on a clone over the corpus on windows (349 decisions, 62 programs), found the facts
differ both ways: 39 kept tighter than the whole decision re-derives, and in some programs a table's length wider ([0, 2⁴⁷]
where the whole decision has [0, 12,582,907]), from kept statements whose fact the whole decision now derives from context.

**The analysis is a function of a statement's context, not of its text and its operands' facts and types alone**: the zone a
guard records, a cell's join, what a host wrote. A pass that rewrites a comparison or realizes a map changes that context, and a
statement nothing in it changed is derived again tighter or looser. So the decision taken again is sound but not the decision:
it could prove less where the whole decision proves, and a program accepted would be refused, which no change to the decision may
do. The context is what the body memo keys an evaluation on (bodymemo-2026-11-28: the cone, the zone's entries in it, the held
cells, the lent buffers). The exact incremental decision is therefore that tabulation carried across decisions, its keys and
records renumbered through each pass; or the factoring before the passes (above). Reverted; the attempt is kept as
`C:/d/oroboros-data/decideagain-2026-12-06.patch` (`ir/decideagain.go`, the seed through `Canonicalize`, the state counter, the
oracle `TestTheDecisionAgainIsTheWholeOne` with its fault).
