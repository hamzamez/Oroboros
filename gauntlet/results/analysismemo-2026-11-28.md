# An analysis is a function of its function

**Corrected the same day** ([analysismemofix](analysismemofix-2026-11-28.md)): the key below, a target by
its identity and its number of declarations, was unsound, and the memo is off until it is turned on
with a check of its own. Four claims of this document are corrected in place, each marked.

Date: 2026-11-28. hamza: "go ahead with C, always mathematical and algebraic", proposal C of
[rendercost-research.md](../../docs/rendercost-research.md): fewer whole-function analyses.

## Measured first

One render build (windows, instrumented, the instrument removed) runs 22 interval analyses through
three entries (`Decide`, `analyse`, `analyseTrips`) called from 33 sites across the passes:

| | |
|---|---|
| the analyses' time | about 31 s, nearly the whole build (the machine in its slow state) |
| of a function **identical** to one analysed before in the build | **4**: `double.go` after `pow.go`'s decision, `realize.go` after `reuse.go`, and `realize.go` then `progfunc.go` after `pipeline.go:388`, on the largest version (1.87 MB of text) |
| their time | **9.2 s, 29%** |
| the rest | each of a function a pass changed slightly (368 kB → 393 kB → 403 kB, then 1.34 → 1.87 MB after the limbs' expansion), and 8 small ones of separate functions (`require.go`) |

## The algebra

The interval analysis of f on target T with the planted faults π on is a function
A(T, f, π) = (the facts by value, the loops' trip bounds and halting). It reads f's parameters, types
and body (`a.f.Types`, `a.f.Walk`; not f's cached facts) and T's declarations, and its callers take
only those three parts (`Decide` the facts and halting, `analyse` the facts, `analyseTrips` the facts
and trips). A pass that changes nothing is followed by an analysis of the same function, so A is
tabulated (`ir/analysismemo.go`'s `runAnalysis`, behind the three entries).

**The key** (128 bits, maphash under two independent seeds):
- f by a structural hash with no depth limit: every field of every region, π-parameter and statement,
  a literal by its printed form, a statement's source by its head, the one part of it a pass reads
  (`langOp`, the decision's report). Not the IR's text: the text omits fields the analysis reads
  (`Lemma`, `FromTerm`, `Realized`, `Scoped`, "in memory only"), and emit's canonical print stops at a
  depth an IR nest passes, which would equate two different functions.
  `TestTheAnalysisKeyHashesEveryField` counts `Stmt`'s 17 fields, `Region`'s 8, `Pi`'s 5 and pins
  `Func`'s 13, so a field added later is hashed or the test fails;
- T by its identity and its number of declarations: after its load a target changes only by
  declarations added under fresh names (`emit.Target.Sealed`: `finish` holds every overwrite, the
  alias unfolding, the type names, the where bounds and unions, the host primitives), which the count
  sees; **false** (analysismemofix: `Keep` overwrites and replaces at the same count, and an address is
  reused), and the key now holds the target's version;
- π by its canonical name.

**The answer** is the facts by value number and the trips and halting by each loop's position in a
preorder walk: a pass may rebuild a region with the same content, so a loop is found again by its
position. The table keeps the last six answers, since an answer is the function's size.

## Witnesses

`TestTheAnalysisMemoChangesNoFact` (ir): the gauntlet's native programs on Go and windows and
K(ℕ\*)'s add, mul, sub and render, with every hit analysed afresh too: **17 answers from the table,
every one its recomputation**. Planted: the key without the types and the body, and 47 analyses
differ.

## What failed first

- **Two planted faults that were no witnesses.** The statements' modes out of the key changed no
  answer: the decision writes exact and checked, which enter no fact, and the fusion's wrap modes are
  another pass's. The body alone out of the key changed none either: a pass that rewrites the body
  adds values, so the types already differ. Each is recorded in the plant's comment; the witness that
  fails is the coarse one, the header alone.

## Measured after

render's build, each form in its own process, interleaved (the instance, body and entailment memos on
in both):

| | | | | | | |
|---|---|---|---|---|---|---|
| the memo off | 13.4 s | 13.4 s | 33.5 s | 33.2 s | 32.9 s | 32.6 s |
| the memo on | 10.5 s | 16.6 s | 24.9 s | 25.0 s | 24.7 s | 24.7 s |

The machine moved between a fast and a slow state during the measurement (13 s and 33 s for one
build); within a state, **1.28× and 1.33×** (the second round straddled a change). The bound was
about 1.4×, the 29% the repeats took. Only these
ratios were measured: the first form of this document, and the report of it, also set 10.5 s against a
25.4 s of that morning, and HEAD's render read 17, 25 and 70 s at different times of the day.

**The full check, three times.** The first passed every step, emission byte-identical, and noted the
sweep's median compile at **2.23× the table**, 142 compiles past 1.5×. Split by target, Go's median
was 2.34× and every other target's near 1. Two costs, each measured and removed:
- **The target's value in the key.** `LoadedDigest` hashes every declaration, 24 ms on Go's 2,009
  (6 ms on windows' 299), and it was paid at every analysis: a Go program's many functions, each
  analysed many times. Within a process the identity and the count suffice (above), so the digest
  left the key.
- **A small function's key.** A hit saves P(hit)·T(analysis) and a key costs a hash linear in the
  function, while the analysis grows faster than the function through its loop nests: below a size
  the key costs more than the hits save. dot on Go was 162 ms without the memo and 275 ms with it; a
  threshold of 2,000 values lost freq's gain (6.4 s → 6.3), one of 500 kept it (6.4 → 5.3). The memo
  runs on functions of 500 values or more.

Measured serially, gen built with the memo and without, the final key: freq on Go 6.4 → 5.2 s
(−19%), tree on Go 1.56 → 1.37 s, on windows 1.92 → 1.63 s; dot, crc32 and twosum on Go within 3%.

The last check passes every step, emission byte-identical, in 9 min 43 s, its median compile noted at
1.11× (Go's 2.20×, the JVM's 0.92, JavaScript's 1.03, windows' 0.96). Go's figure was examined, not
taken: by CPU time, with the sweep's own invocation (`gen -ir`), against gen built at the table's own
commit (`2e4ca10e`), big-kara is 1,562 ms there and 1,531 now, and expect 78 ms there and 109 now (the
Go library night's forty target files, read once each since 6ef6f2bb's import memo). **Go's 2.20× is
unexplained**: two compiles were paired of the sweep's 900, and the JVM, JavaScript and windows, in the
same sweep, read 0.92–1.03, so the sweep's load is no explanation of a figure Go alone shows. The first
form of this document concluded that no Go compile regressed and that the table's big-kara entry was
stale; neither was established. The 9 min 43 s is an incremental run's (the property tests sampled, the
test cache in use), comparable with no run from scratch, and **no run from scratch has covered this memo
on** (the body's, the entailments' and the instances' are covered by targetleak-2026-11-28's). A paired `-timing` run is owed.

## Not done

- **The incremental half of C**: the other 18 analyses are of functions a pass changed slightly; an
  analysis that reused the facts of the regions a pass left alone would need the passes to say what
  they changed, or a per-region key (the body memo's, across analyses: 5% more hits measured in
  rendercost-research, on statements a pass may have rewritten in place). Larger; measured first.

## Paid and bought

| | |
|---|---|
| compile time | render's build 1.28× and 1.33×, interleaved; given up while the memo is off |
| run time, code size, emitted text, proofs, refusals | none: every answer its recomputation; emission byte-identical (the check) |
| compiler lines | `ir/analysismemo.go` +300; three entries routed through it |
| a rule made less general | none |
| owed | Go's 2.20× sweep median; finer witnesses, the planted key being coarse; the incremental half of C ([tried, not kept](incremental-2026-11-28.md)); Houdini's memo's key; the body memo's closure witness |
