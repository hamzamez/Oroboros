# The claims' decision: Houdini's order, and a target's claims once (assessment-2026-12-06b item 2, the rest)

Date: 2026-12-06, after [factor](factor-2026-12-06.md). The two costs
[slowcompiles](slowcompiles-2026-12-06.md) named and left owed: tree on the JVM's prover, and the target's claims decided by
every compile.

## Houdini, the first state before the next

The claims' prover infers loop invariants by Houdini (Flanagan and Leino 2001): from a set of candidates, drop each one not
inductive, until none is dropped. The result is the greatest inductive subset, which is unique because a union of inductive
subsets is inductive, so it is the same in whatever order the candidates are asked. The prover was already incremental: an
obligation is asked again only where a candidate that proved it is dropped. It asked each candidate's obligations together,
though: its first state at the loop's entry, then each next state at a back edge. A candidate false at its loop's entry was
therefore asked of its next states first, and every obligation leaning on it was asked again once it was dropped.

The obligations are now asked by kind: every first state, then every next state (ir/invariant.go). A candidate false at entry
is dropped before anything leans on it.

Measured on tree on the JVM, the sixth slower compile: asks 6,366 → 5,161 for gen-run and 1,231 → 947 for gen-measure, the same
468 and 125 drops, the same output byte for byte; the compile 2.07–2.21 s → 1.72 s, 0.83×.

## A target's claims decided once on it

A target definition's claim (`lang.map-cells`, `llvm/os.max-len`, …) is decided under its header's sets, of names only its target
binds. It is the same theorem for every program staged on that target. One compile stages several: the entry's, each
realization's and each theory's instance, and the retry without generality. Each decided those claims again. The claim is now
decided once on its target and kept on the target's cache (`Target.Cache`), keyed by its name and the planted faults on, as the
theories' instances are (natmemo-2026-11-28). A refusal is not kept: each program says its own. A program function registered
since (a kept function, a callback) is a name no target definition reads, so the target's version is no part of the key.

Measured, against 7ae0cf58 with the Houdini order: twosum 602 → 569 ms, find-win 417 → 355 ms, horner 393 → 324 ms
(0.83–0.95×), the emitted text the same.

## Paid and bought

- **Compile time**: tree on the JVM 0.83×; windows programs 0.83–0.95×.
- **Run time, code size, proofs, refusals, emitted text**: unchanged (held by the check).
- **Compiler lines**: about 40.
- **Rules made less general**: none.
- **Witnesses**: `PlantTargetClaimEach` (TestATargetsClaimIsDecidedOnce: the cache answers twosum's target claims, and with the
  fault none). Houdini's order has no fault to plant: any order reaches one fixed point, so a fault would change only the cost.

## Not built

- A demand-driven Houdini: tree's gen-run still asks 5,161 obligations of its 864 candidates, of which 396 survive, and how many
  of those any claim reads is not measured.
- The target's claims checked once by a test rather than once a compile (slowcompiles' suggestion); the cache makes them once a
  compile, which is what was measured to cost.

## `-timing`, the night's work together (61965e46)

On a quiet machine (calibration 718 ms on one P-core): compile time **0.76× the baseline**, the old compiler at ae4f4d5, median of
219 compiles over 300 ms; 82 compiles read faster (merge 0.01–0.02×, freq 0.21–0.47×, bsearch 0.06–0.23×, stein on windows 0.42×,
popcount 0.51×); 26 suspects swept twice, 8 kept and paired serially, 7 cleared (tree on Go, the JVM and windows 1.19–1.22×, trp
on windows 1.11×), **one confirmed: ybc7289 on windows, 2.14× paired** (671 → 1,437 ms), one of the six slower compiles still.

Its time is the representation passes deciding the inlined program again, and the factoring keeps nothing of it: its calls take
numbers of N (`num.decimal`, `num.sexagesimal`, `num.digits`) and strings. Taking strings and constant arguments as a shape's was
built and measured: ybc kept two definitions and compiled in 1.19× the time it took keeping none, and thirteen other programs
moved 1.01× together, so it was reverted. Owed: a kept function over numbers of N (their scaled words), the shape ybc needs.

The table is not accepted: its baseline is the old compiler's, which plan item 2 is measured against, and accepting would make
ybc's time the baseline.
