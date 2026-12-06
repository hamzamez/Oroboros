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
