# A loop's widening thresholds, witnessed: a trimmed length, and a table's length read from outside

2026-11-16. A witness owed since [strings-2026-11-16](strings-2026-11-16.md). When `ascii` became a
language definition, `TestALimbValueRendersOnWindows` lost its assertion, and with it the only program
that `PlantLoopThresholdFault` reached. On 2026-11-16 a full emission sweep with the fault planted gave
the same proof counts (8,852 of 8,906 operations, 924 of 962 loops) and the same emitted text. The
time limit was 45 minutes, after which a negative result would have been written down here instead.
The witness was found in about ten.

**Per-loop thresholds are needed, and two programs show it on four targets.** Writing the witness
also exposed a gap in the rule as it was stated: a table's length is part of the fact a loop reads
from outside, but it was not read as a threshold. So the idiomatic `i >= len(a)` form of the first
witness was refused even without the fault. It is accepted now, with its own planted fault.

## 1. When a proof is the threshold's alone

A loop's interval fixed point is reached by an ascending iteration widened up to thresholds (rounds 3
to 18), then plain widening, then two descending rounds, then the trip bounds (Theorems 1 and 2,
`ir/trip.go`). An end that the ascending iteration overshoots comes back in one of two ways:

- **by the descending iterations**: cur ⊓ F(cur) recovers an end when F bounds it independently of
  cur on that side. Here i ≤ len − 1 comes from the guard's π, whatever i's fact was;
- **by a trip bound**: a parameter whose step Δ is bounded, over a loop whose back edges a ranking
  parameter bounds.

Neither applies to a **selection that passes itself through**, p ← `if c { e } else { p }`:

- p's component of F is the join of e's interval with p's own, so F(cur) ⊒ cur on p and the
  descending iteration leaves p where it is;
- p's step, e − p, is a jump and no constant, so Theorem 1 gives p ≤ z + B·max Δ, which is useless
  when Δ's end is itself p's lost end.

So p's end is wherever the ascending iteration stopped it: at a threshold, or at ±∞. Render's `top`
had exactly this shape (`if m > 0 { 19 - k } else { top }`), and so does every "last index where"
loop. Two things then decide whether the proof survives, and each witness isolates one:

1. **The stop must be in the set.** If e climbs through a guarded i to len(a) − 1, the threshold that
   stops p is the neighbour of len(a)'s end. That end is in E_L, the ends of the facts the loop reads
   from outside, and it is no constant, so the function's thresholds lack it. The function's set
   (`thresholds`, its constants only) has nothing between 1 and the word's top, so p goes to the
   word's top whatever the number of rounds.
2. **The rounds must suffice.** An end moves one threshold per round, and the threshold rounds end at
   16 (`thresholdRounds`). Constants used only elsewhere in the function are stops the loop has to
   walk through. With more than 16 of them between p's start and its bound, the plain widening takes
   p's end to ∞.

## 2. The witnesses

`cmd/gen/loopthresh_test.go`, through the whole compiler (the refinement layer included), on Go,
JavaScript, the JVM and windows:

- **`TestATrimmedLengthNeedsItsLoopsThresholds`**: the length of a table without its trailing
  zeros,

  ```oro
  loop i = 0, last = -1 {
      i >= len(a) -> last + 1
      else -> again(i + 1, if a[i] != 0 { i } else { last })
  }
  ```

  in two forms, `len(a)` in the guard (*inside*) and `n = len(a)` bound before the loop (*outside*).
  Both are accepted on the four targets.
  - With `PlantLoopThresholdFault` (the function's thresholds), both are refused on Go with the
    premise computed: "a result is [0, 9223372036854775808]", which is `last`'s fact at the word's
    top, plus one.
  - With `PlantLoopThresholdNoLength` (E_L read as scalars only, as shipped), *inside* is refused
    for the same reason and *outside* is still accepted, so the plant takes away exactly the length.
- **`TestALoopsThresholdsAreItsOwnConstants`**: mechanism 2. A `top` like render's, descending as
  1000 − k while k < n, sits in a function whose other expression has 23 coefficients (3 to 97, about
  69 thresholds with their neighbours). The loop's own set is {0, ±1, 999..1001, the word's ends},
  and it converges well inside the threshold rounds. With the function's set, k climbs one threshold
  per round, the 16 rounds end far below 1000, and top's low end goes to −∞. It is accepted on four targets, and with
  `PlantLoopThresholdFault` Go refuses "2 of 49 integer operation(s)": t·4503599627370 and the sum.
  On windows, the same `run` called from a `main` with a literal shows the fault differently. P8's
  contract no longer proves `run`, so P4 inlines it into `main`, the verdict is unchanged, and the
  emitted text is not. The export alone is the clean witness.

Not a witness: **a running maximum of elements**, `m ← if a[i] > m { a[i] } else { m }`, is proven
with and without both plants. a[i]'s element fact reaches m whole in the first join, before the
widening starts, so element ends need no threshold. They are not added to E_L.

## 3. The change

`loopThresholds` (`ir/interval.go`) reads, for each value the loop uses and does not define, its
length's ends as well as its value's. `len` is a function of the immutable table, so `len(a)`
computed in the body is a fact read from outside. A guard i < len(a) then stops an index, and every
selection of it, at len's end's neighbour (here max_len − 1). This is the rule's own statement,
E_L = "the ends of the facts of the values L uses", which had been implemented for scalars only.

## What failed first

- **The task's guess at a mechanism was the second one, not the first.** The first program tried
  was the rounds mechanism (25 constants, a loop of 1000), and it showed the loss at once. But the
  first natural program, the trimmed length, needs no extra constants at all. Its stop is a fact's
  end, which the function's set never had.
- **The idiomatic form of that program was refused with no fault planted**, on all four targets
  ("a result is [0, 9223372036854775808]"). That is the gap in §3.
- **The rounds witness was refused on JavaScript** with the first multiplier (≈ 2⁶²/1000), which is
  above that word, ±(2⁵³ − 1). The multiplier is now ≈ 2⁵²/1000.
- **The earlier failed attempt** (a loop from 100 down to 0, the exit indexing `a[top + 100]`) was
  recovered for the reason in §1. A counter guarded on itself is recovered by the descending
  iterations, and the refinement layer proves the index anyway. A witness needs the pass-through
  arm and an obligation only the IR's decision reads, here a word bound on `+` or `*`.

## Paid and bought

- **Compile time**: the full `cmd/check` run gave 0.96× the baseline, with 0 of 5 suspects confirmed
  (freq on windows cleared at 1.09× paired). An earlier `-only emission` sweep of the same code gave
  1.03×. Its second sweep kept 5 of 6
  suspects, and the serial pairs cleared four. **freq on windows** was confirmed at 1.53× in the pair
  (52.5 → 80.3 s), which a re-measurement does not support:
  - against the baseline's `gen` built from a worktree at 0d89c7b, three alternating serial rounds
    gave base 63.9, 62.6, 37.1 s and new 68.6, 60.3, 62.1 s, medians 62.6 and 62.1;
  - the new `gen` against one with `PlantLoopThresholdNoLength` built in gave 54.7 and 71.3 s against
    66.7 and 64.0 s;
  - the emitted `.ll` was byte-identical in every one of these runs.

  freq's compile on this machine ranges from 37 to 89 s within one hour, so the gate's pair read the
  noise. **The decision alone**, as the best of five serial runs:

  | program | per-loop | function's thresholds | E_L without lengths |
  |---|---|---|---|
  | json/tree (go) | 33.1 ms | 32.1 | 31.5 |
  | json/tokenize (go) | 21.1 | 18.7 | 20.5 |
  | big/render (windows) | 13.0 | 12.1 | 13.7 |
  | io/jsonfmt (windows) | 90.7 | 96.6 | 104.2 |
  | hash/crc32 (windows) | 19.2 | 17.3 | 22.5 |

  This is within ±15% of the noise floor either way, and the proof counts are equal across the three
  modes. Computing a set per loop costs about what the rounds it saves are worth. "Fewer thresholds,
  fewer rounds" measures nothing on the corpus.
- **Run time**: none. The emitted text is byte-identical on every source × target.
- **Code size**: none, by the same.
- **Proofs**: unchanged, 8,852 of 8,906 operations and 924 of 962 loops. No corpus program has the
  shape §1 describes, which is why the fault reached none.
- **Refusals changed**: a selection of an index guarded by `len(a)` in the loop, such as the trimmed
  length, is accepted where it was refused on all four targets.
- **Compiler lines**: `ir/interval.go` +28 / −11, of which 12 code lines (the length's ends, and the
  plant) and the rest the rule's comment and the plants' comments. Tests: `cmd/gen/loopthresh_test.go`
  +93. `cmd/build/render_test.go`'s comment now names the new witnesses.
- **Language lines**: none.
- **Rules made less general**: none.

## Proposal

**Keep per-loop thresholds.** The two mechanisms in §1 are real, each has a natural program, and the
measured cost is inside the noise. The fault now reaches a program again, so its witness can fail.

## What was not built

- **A differential case for the trimmed length.** It would run the answer on four targets, but it
  would also change the pinned counts that every assessment quotes, for a program whose proof the
  witness already asserts. That is owed, if the corpus is to hold the shape.
- **Element ends in E_L**, measured as not needed (§2).
- **A threshold for a guard against a value computed in the loop from something other than a
  table's length** (`i < f(a)` for a pure f with a fact). Nothing names it.

## Brought to main, 2026-11-30

This was written on a branch that was not merged. The rule it built, a table's length among the ends a loop reads, was
built again on main for a merge's indices ([preorder-2026-11-26](preorder-2026-11-26.md), with the elements' ends, and
only of the components a loop reads), so what is merged is the two witnesses, its faults `PlantLoopThresholdFault` and
main's `PlantTableEndsUnread`. Since ADR 0150 the faults refuse nothing: the value is held past the word, and the export
answers `*big.Int` where it answers `int`, which is what the tests read.
