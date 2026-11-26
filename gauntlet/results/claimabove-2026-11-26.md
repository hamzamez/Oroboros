# A claim above the word is decided like any other (ADR 0179)

Date: 2026-11-26. The plan of assessment-2026-11-26, item 1 (hamza, 2026-11-26: "plan approved, go
ahead"), decided on chapter 7 §7.10 ("agree, the uniform rule").

## The law

A result's set is a claim: an obligation at the definition, proven or refused (ADR 0072), and half
of a claim is an obligation unchecked, where half of a premise is a weaker assumption. So every
finite end of a result's set is a conjunct, past int64 a constant of ℤ, and a claim above the word
is decided where one inside it is. Deciding it needs a decision exact at every size: an interval's
end is an integer of any size; ℤ's bit operators fold on closed integers; a product along a loop is
bounded by Theorem 3, p_k ≤ z.hi · Π_{i<k} uᵢ, the exact product of an arithmetic progression where
the factor is a counter.

## What was measured

- **The wrong answer**: `fn h(n ∈ Nat) (0..2^80) { n * n }` returned 2⁸² at h(2⁴¹), checked by
  nothing; `big-sign` printed −2²⁰¹ + 1 past its claim −2²⁰⁰..2²⁰⁰, the one set (−2²⁰¹, 2²⁰¹)
  admitting it.
- **The uniform rule alone refused six programs**, all with true claims: four products along loops
  (`fact-limbs`, `big-select`, `render`, `big-divmod`'s `scaled`), and two past the decision's
  precision (`big-mul`'s c·(c + n) ≈ 2¹⁹³ past the 192-bit ends; `big-bits`' bit operators, ⊤ past
  the word).
- **With the precision and Theorem 3**: every program compiles, 613 emitted where 612 were (`inz`
  now emits); 14,197 of 14,251 operations and 1,840 of 2,144 loops proven, the 54 unproven the same.
- **Exactness**: `fact(n ∈ 0..50)` claimed 0..50! is proven and 0..50! − 1 refused; claimed 0..2²⁰⁰,
  refused (50! ≈ 2²¹⁴).
- **popcount on windows**: its binary 69,632 → 81,408 bytes, run time 36–38 ms against 39–48 ms
  interleaved (no slower; process start dominates); output identical.

## What was built

- **core/read.go**: `rangeClaim`, every finite end of a result's set, its fault
  `PlantResultEndsDropped`; the codomain of an arrow (ADR 0178) read as a claim too.
- **ir/decide.go, ir/big.go**: a claim's run-time exception and its fits reached only under
  `PlantClaimAtRunTime`.
- **ir/endpoint.go**: an end past 2¹⁹⁰ exact, its digits a string compared by value; ∞ only past
  2^(2²⁰); `PlantEndsSaturate`.
- **core/reduce.go**: &, |, ⊕, ~, <<, >> and `mod` folded on closed integers, a negative count or
  modulus not; `PlantBitsUnfolded`.
- **ir/trip.go**: Theorem 3, `productInterval`; `PlantNoProductBound`.
- **emit/linear.go**: a linear term whose arithmetic leaves int64 is `bad`, no linear term;
  `PlantLinearWraps`; and a let past the fragment, x = C + R with C past int64, held as its sound
  weakening by its sign, x − R ≥ 1 (or ≤ −1), so y = 3.1·10⁵⁷ + z is still not 0
  (`assumeBigOffset`, `PlantBigOffsetDropped`).
- **ir/keep.go**: a kept definition's declared result set is its post too, decided at the
  definition, so a call assumes it (`PlantKeptRangeDropped`).
- **The book**: §7.8's sentence and §7.10, `wide` proven and `square(n ∈ Nat) (0..2^80)` refused;
  §13.7 rewritten, its premise false ("it cannot see that the factors are 1, 2, 3, …"): `fact`
  over 0..21 refused with 21! as its bound and over 0..20 proven as written, its guard gone; §13.8's
  `ones` 60 → 4 operations held exactly (3¹⁰⁰⁰ a point now); chapter 17's table of walls without
  "`p * i` stays small over 20 trips"; findings 60 and 63 closed.
- **Tests**: `TestAClaimAboveTheWordIsDecided` (cmd/build): the false claim refused, `wide`, `sq`
  past 2¹⁹⁰, the bit operators, 50! exactly and under 2³⁰⁰ proven and run, 50! − 1 and 2²⁰⁰ refused,
  the wrapped let refused; `TestTheBitOperatorsFoldInTheIntegers` (core); `TestAnEndPastEIsExact`
  (ir). **THE PLANTED FAULTS**: the far end dropped and the claim left to the run time (each
  accepts the false claim), the ends saturating (`sq` refused), the bit operators unfolded (the fold
  undone), no product bound (`fact` refused), a linear term wrapping (the false claim proven).

## What failed first

- **The six refusals**, above: the uniform rule's consequence, not named when it was proposed; hamza
  chose precision first, then the proof.
- **`-checked` does not trap an unproven claim**, inside the word or above it: so the rule is
  decided or refused, and "trapped under `-checked`", which the question's answer had said, would
  have been a second rule.
- **A false claim proven by the logic** (the context's item 6): `p = 2^200; 0 - p - p` in
  −2²⁰⁰..2²⁰⁰, the linear facts holding p as its Horner form wrapped in int64. Older than this step,
  reached now because a claim past int64 reaches the logic.
- **The bit fold's first witness proved nothing**: with ends exact, the IR's interval rules decide
  `b`'s claim on points, so the fold's witness is its normal form (core's test).
- **Three IR tests pinned the old rule**: the ends' saturation, the sign path's fault, and an
  anti-vacuity guard counting fits that Theorem 3 makes unneeded; each read and changed on purpose.
- **The first full check found what the corpus did not**, in tests whose programs are not in it:
  - the wrapped-constant refusal cost a true proof: Algorithm D's y = 3.1·10⁵⁷ + z ≠ 0 had been
    "proven" from the wrapped constant, sound by luck; the weakening proves it soundly;
  - a kept definition's result set was not its post: `outer` over a kept `calc` read [−∞, +∞],
    where the old rule had passed `outer`'s claim undecided; now the range is assumed at the call;
  - a bounded quotient's claim 0..2³⁰⁰ was false (3³⁶⁰ / 7⁴⁰ has 459 bits) and relied on the
    run-time crash: now 0..2⁴⁶⁰, proven, and the false one refused;
  - two faults lost their witnesses because a closed difference or bit expression is now a point:
    their operands made opaque, as Algorithm D's test already did;
  - one compiler-step group ran past 40 minutes: the new tests had no recorded times
    (`testtimes.txt`), so the schedule weighed them at the median. **The check cannot re-record
    them**: groups.go says the table is "written by -accept -retime", but `-retime` is refused
    without `-timing`, which runs only the emission step and so measures no test. The run was
    made with `-testprocs 10`; the defect is flagged for its own step.
- **The second full check found three more**:
  - a consent written as a false claim: `fn add(a ∈ Int, b ∈ Int) (-2^64..2^64) { a + b }`, which
    the old rule never decided, its parameters now words;
  - a test that recognized a value taken whole by the text of the claim's fit, now gone;
  - the weakening first chosen at the word's end, x − R ≥ 2⁶³ − 1, duplicating the closed let's
    rule (a ≥ 1 for a = 3^100), which keeps the sign alone because a bound at the word's end
    overflows the fragment's own combinations: narrowed to the sign, and to a term with a
    variable, both faults witnessed again.
- **The sorted copy's test split in four**, so the schedule can place its three-minute fault apart
  until the check can record test times.
- **The book's chapter 13** said the compiler "cannot see that the factors are 1, 2, 3, …": now
  false, rewritten.

## Paid and bought

| | |
|---|---|
| compile time | none measured beyond the check's note; an end past 2¹⁹⁰ allocates its digits, which only such programs make |
| run time | a claim's fit removed wherever one stood (render, big-negmid, big-sign, …); popcount on windows unchanged |
| code size | popcount's windows binary +17% (its products now facts the selection specializes on) |
| proofs | every program compiles; the corpus's unproven operations unchanged (54) |
| refusals changed | a claim above the word unproven is refused where it ran checked; a false claim the logic proved is refused |
| compiler lines | core +124, emit +143, ir +261, tests +278 |
| documents | ADR 0179; the book's §7.8, §7.10, §13.7, §13.8, chapter 17's walls, findings 60 and 63 |
| a rule made less general | none: fixed limbs keep their width's traps, and an operation with no finite fact its fit |

## Not built

- The ADR 0105 fast path's measure: an end past 2¹⁹⁰ is rare, its cost unmeasured beyond the check.
- Theorem 3 for a factor that is a parameter stepping by a variable amount, or a product of two
  parameters: each when a program asks.
