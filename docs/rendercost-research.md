# Why one render costs 25 seconds: a loop nest's analysis is exponential in its depth

2026-11-28. hamza: "write the research note on render's cost" (natmemo-2026-11-28's second
proposal). Measurements here are of one build of K(ℕ\*)'s `render` instance on windows
(`buildNatCallee`, alone, serial, warm), instrumented and the instrument removed.

## 1. What render is, and what it costs

`render` (`emit/natnum.oro`, ADR 0111) is a numeral's text: `render1`, repeated short division by
β = 10¹⁸ below 32 digits, an outer loop over the characters around `qrem`'s loop; and `render2`, the
tree of divisions, `kdigits`' loop over levels around `kdlevel`, Algorithm D at each node
(`msub`, `fix1`, `qhat`, `nshift`, each a loop). Of K(ℕ\*)'s operations only the ones in `natCalled`
are calls; everything render reaches besides is inlined into one function, so its loops nest three
deep.

| | measured |
|---|---|
| one build | **25.4–26.2 s** (windows; windows32 19 s) |
| in the compiler step | 32 builds, 1,282 s, before natmemo; `render~tok` and windows32's 316 s more |
| where (profile) | the interval analysis 16 s (64%), the refinement layer's loop invariants 6 s (24%); the collector 38% of all CPU |
| whole-function interval analyses in one build | **22** (the decision, then `afterRung`'s passes, each re-analysing) |
| loop-body evaluations in one build | **361,883**, about 16,400 per analysis over about 21 loops |
| the heaviest loop statements | 15,996, 15,375, 14,760, 11,856, … evaluations each |
| nesting depth | 3 |
| for comparison, `add` | 0.94 s, 6,994 evaluations, depth 2 |

## 2. The algebra: the iterate of an iterate

The interval analysis abstracts a loop as the Elgot iterate of its body (ir/interval.go `loop`):
ascend with joins for three rounds, then widen to the loop's thresholds for up to sixteen
(`thresholdRounds`), then widen plainly, to a post-fixpoint within `loopBudget` = 64 rounds; descend
twice (cur ⊓ F(cur)); evaluate once more at the result; and refine by trip counts up to four times,
each a further evaluation. Each round evaluates the body **whole**, and a loop inside it is
analysed afresh, to its own post-fixpoint, every time. So if a loop takes R evaluations of its body,
a nest of depth d evaluates its innermost body

    E(d) = R₁ · R₂ · … · R_d  ≈  R^d

times. At render's depth 3, 25³ = 15,625: the heaviest statements' 15,000–16,000 evaluations are
this product. This is the known cost of the recursive iteration strategy (Bourdoncle, "Efficient
chaotic iteration strategies with widenings", 1993): an inner component is re-stabilized at each
iteration of the outer one.

**But the body's evaluation is a function.** Evaluating a loop body region B is a deterministic map

    F_B : (the facts of B's parameters, of the values B reads from outside it, and of the analysis
           state B reads: the assumptions, the pending conditions) →
          (the facts of the values B defines, B's exit facts, its loops' trip counts and halting,
           the state B writes)

and the outer iteration calls F_B again and again, often with an argument it has already seen: a
round after the outer facts have stopped moving, the descending rounds and the final evaluation
where they do not narrow, the trip refinements that tighten nothing.

**Measured: 81% of render's body evaluations repeat an input already seen at the same loop in the
same analysis**: 293,324 of 361,883, the input keyed on the parameters' facts and every free value's
(the values a region uses and does not define, its π-sources among them). Across the 22 analyses the
same statements repeat 19,499 more (5%), but a later pass may have rewritten a body in place, so
those are not safely the same function. (A cruder count, the parameters alone against the previous
evaluation only, found 67,105, 18.5%.)

So the analysis computes a function, and computes it at the same argument most of the time. The
literature's answer is to tabulate it: Sharir and Pnueli's functional approach to interprocedural
analysis (1981), Reps, Horwitz and Sagiv's tabulation (POPL 1995), and the local solvers that memoize
each unknown's value and recompute only what an input change reaches (Vergauwen, Wauman and Le
Charlier's top-down solver, 1994; Seidl and Vogler's improvements, 2021, Goblint's). Here the
"procedure" is a loop body and its "call" the outer round.

## 3. Proposals

**A. Tabulate the body's transformer (exact).** Memoize F_B per loop statement within one analysis:
key the parameters' facts, the free values' facts and the state B reads; record what B writes (the
facts of the values it defines, its exit facts, its loops' `trips` and `halts`, the `assumed`,
`held` and `lentOut` entries it adds, `pending` and `lossy`); on a hit, replay the record instead of
evaluating. Since the analysis's every answer is then the same, the IR, the proofs and the emitted
code are byte-identical, which the emission step checks on every program and target.
- Bound: at most 68,559 of the 361,883 evaluations (the distinct inputs), fewer in fact, since a hit
  at an outer loop also skips everything beneath it. On render's interval part (16 s), between 5×
  and the cost of computing the keys.
- Cost: the key is the facts of a region's free values, tens of them, compared directly, not
  printed; the record the facts of the values the region defines. The free values of a region are a
  function of the IR, computed once per statement per analysis.
- Its witness: the analysis with and without the memo on the corpus, every fact equal (a test over
  the gauntlet's and the examples' functions), and a planted fault, a key missing one component (the
  assumptions), which the witness must catch on a program where an inner `assume` narrows a value the
  loop reads. The memo is sound only if the key holds everything B reads; that is the claim the
  witness tests and the review checks against the struct's fields.
- `relate`'s per-statement memo (`related`) already does this for the relational difference, the
  same idea at a smaller grain.

**B. Break the nest with contracts (modular).** A call is summarized by its callee's declared sets
(Hoare's procedure rule): the caller's analysis evaluates the call once per round, not the callee's
loops. So if `qrem` (render1's inner loop) and Algorithm D's node (`kdlevel`) were called instances,
like `add` and `mul` (`natCalled`), render's nest would be depth 1 or 2 and its cost a sum of the
parts', each analysed once (and memoized by natmemo). Against it, `natCalled`'s own comment: a
small instance is inlined because its result is bounded relationally (a remainder below its
divisor), which a declared set cannot say, so the caller's proofs could fail, and a call costs at run
time. A measurement, and possibly a richer contract (a `where` relating result and argument), before
anything.

**C. Fewer whole-function analyses.** 22 per build: each pass after the decision re-analyses the
whole function. A pass that rewrites a few regions could keep the others' facts (incremental
analysis), or the passes could be ordered so that fewer need fresh facts. Larger, and its gain
bounded by what A leaves (A's memo makes each analysis cheaper; C makes fewer of them).

**D. The refinement layer's loop invariants**, 24% of a build (Houdini over Fourier–Motzkin
entailment, per loop): the same nested structure, to be counted before anything is proposed.

**E. The collector**, 38% of the CPU: the analysis allocates a slice of facts per round and maps per
analysis. A tabulation (A) removes most rounds and with them most of the allocation, so E is measured
after A.

## 4. Built: A (bodymemo-2026-11-28)

The tabulation is built (`ir/bodymemo.go`), keyed on the body's cone (its free values and the lossy
pending conditions' operands, closed upward under definition and π, stopping at parameters), the zone,
held cells and lent buffers at the cone's places, and the body's parameters: every fact of a 32-function
corpus the same with it and without; render's build 1.55× faster, the corpus's analyses 1.4×, the
emission byte-identical. The bound of 5× is not reached: the memo removes the loop iteration's
repetition only. Owed: a witness for the cone's closure; then C and D.

**D, built** (entailmemo-2026-11-28): the repetition is one level below the invariant searches, in
the entailment questions they ask, 82.5% asked before; `entailsFM` reads only (le, eq, g), so it is
tabulated, each term hashed once by a multiset hash: render's build 1.45× more, every answer its
recomputation on the corpus, emission byte-identical.

## 5. Recommendation

A first: exact, so byte-identical; local to `ir/interval.go`'s `loop`; its premise (the transformer
is a function of a stated key) checked by a witness and a planted fault; and the measured repetition
(81%) says it pays. Then measure render's build again and decide B, C and D by what remains.
Time limit: one working session for A, its witness and the measurement.

## 6. What is not proposed

- **Fewer rounds or earlier widening** (a smaller `loopBudget` or `thresholdRounds`, no descending
  rounds, inner loops widened at once): each changes facts, so proofs and emitted code, and the
  thresholds are measured precision (Blanchet et al. 2003). A trades nothing.
- **Starting an inner iteration from its previous post-fixpoint** (a warm start): sound from below
  the new least fixpoint, but widening is path-dependent, so the result may differ.
- **Removing render2 below some size**: render's algorithm is ADR 0111's, measured against Go's
  printer; the cost here is the compiler's, not the program's.
