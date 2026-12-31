# ADR 0214: Legality per instance, representation per shape

Status: **items 2 to 4 reversed by [ADR 0325](0325-one-way-of-sharing-a-body.md), 2026-12-31**. Accepted (hamza, 2026-12-06: "go ahead. always mathematical and algebraic", on route 2 of
[slowcompiles-2026-12-06](../../gauntlet/results/slowcompiles-2026-12-06.md); the research note
[factor-research.md](../factor-research.md); built in [factor-2026-12-06](../../gauntlet/results/factor-2026-12-06.md))

## Context

On LLVM the evaluator stages every call of a definition inlined, as a block, and makes blocks functions only after IR_P
(`ir.Outline`, step 3's "facts per instance, code per shape"). Every pass between legality and IR_P therefore runs on the whole
inlined program, and the decision is taken again after each of them. That was half of the six compiles `-timing` found slower than
the old compiler (twosum on windows 3.95×). The old compiler decided a program's definitions as functions (ADR 0113). Two attempts
to make the decisions cheaper without changing what they decide failed, because the analysis reads a statement's context
(slowcompiles §2–3).

## Decision

1. **Legality is decided per instance**, on each entry staged with every definition inlined (ADR 0210): the claims, the decision,
   termination. Nothing after it decides a verdict.
2. **The representations are chosen per shape.** On a target that prints functions (LLVM), a definition is staged a second time
   as a function at the hull of its calls' facts and taken through the passes once (`ir.KeepDefinition`); the entry is staged again
   calling it. A pass is sound under any facts that contain the true ones (ρ and ι are monotone in the facts, factor-research §2),
   so each call computes what its instance inlined computed. A kept function is its definition at its hull: two entries' calls at
   one hull call one function.
3. **A shape is several calls of one class in one entry**:
   - each call's values the word's (integers bounded inside it, truth values, tables of such integers), of one shape and sorts;
   - at least two such calls (one shares nothing, and kept it is only a call, its specialization lost);
   - within one entry, an entry being a host's function of its own, specialized to its own calls;
   - no truth value read: 𝔹 = 1 + 1 is a sum whose one use is to be chosen by, wherever it is yielded to, and a call
     materializes the case of a case inlining fuses (the outliner's `chosenAfter`, treeshape-2026-12-03); print_int's, which no
     caller reads, is no case.
   A call any instance of whose application is not of the shape is inlined at every instance, by the application's node.
4. **The second staging decides nothing.** It computes the values the first computed, so a claim proven at each instance is
   believed, an operation proven inside the signed word at each instance of its application is held proven (`ir.HoldNodes`; an
   application folded at an instance to a value past the word is held at none), and a kept function's call owes nothing, its
   results' hull believed as a host's `ensure` is (`emit.Prim.Factored`).
5. **One class**: a function whose hull holds an operation in ℤ (D_A, ADR 0150) is not kept, nor an entry whose second staging
   holds one the first did not.
6. **P4's net** (ADR 0102): a definition whose passes refuse at its hull is inlined. An entry whose second staging fails in any way,
   or keeps nothing, is compiled from its first staging, continued through the representations, byte for byte what Complete makes.
7. **The count** is legality's, each instance's, with what the representations' terms add counted once a function: the entry's,
   and each kept function's at the first entry that calls it (5(c)'s rule for the terms).

## Why not

- **A memo of the analysis across the passes' decisions; a decision taken again only where a pass changed something** (slowcompiles
  §2–3, both measured and reverted). The analysis reads a statement's context: the passes move pointers, renumber values, and change
  the zone and what is held. Exactness needs the context tabulated with the statement, which is the factoring by another name.
- **Outlining at IR_A, after legality, from the inlined entry** (factor-research §3's first design). The outliner of IR_P erases πs
  because the decision is done, and an outlined block's facts would be decided again from its parameters at the first pass anyway.
  Staging a definition again at the hull gives the function the evaluator's own staging, with no anti-unification to rebuild.
- **A kept definition at its header's sets, as ADR 0113 kept one**: a header's `Int` is ℤ, and a call's class is its facts', not
  its header's. print_int's `n ∈ Int` kept at ℤ would compute every call in arbitrary precision.
- **The second staging deciding its own legality.** Its facts forget the relations a hull does not hold (j < len(a) at twosum's
  `first`), so it would refuse what the first proved, and the factoring would change verdicts.
- **A cost model choosing which programs to factor.** The share of the inlined program the kept definitions cover predicted nothing
  measured: freq kept 7% of its statements and compiled in 0.72× the time, words as much and took 1.2× (before item 3's rules).
- **A shape across entries.** tree's `walk`, one call in each of its two entries, kept as one function made the measured entry
  1.5–3.5% slower for no compile time.
- **Recording a call's arguments as a use on its mark, in the entry itself.** A use every pass sees changed what they chose (the
  exact demand, liveness, the numbering), in 46 of 268 programs. The arguments are read off a copy, decided once alone.
- **The rung's flag (`Wide`) for one class.** It is read off the text, and every program printing an integer names `decimal` in a
  dead arm; the exact demand is the semantic one.

## Consequences

- Compile time on windows: the five of the six slower compiles that are windows', twosum 0.29×, find-win 0.42×, wndproc-win 0.55×,
  horner 0.59×, and ybc7289 1.04× (it keeps nothing); freq 0.72×, jsonfmt 0.82×; none past 1.08× (factor-2026-12-06).
- Emission changes on the LLVM targets where a definition is kept: a function `f#kept` (`f#kept~2` at another hull) per kept
  definition, called. Answers, verdicts and refusal texts unchanged; notes said by the kept function's name (`fnv64#kept: …`).
- The counts change on the LLVM targets: ι's loops and operations counted once a function, as 5(c) counts them.
- Witnesses: `PlantShapeOneInstance` (a wrong answer on both windows triples), `PlantShapeAnyCall`, `PlantShapeOfOneCall`,
  `PlantShapeAcrossEntries`, `PlantPredicateKept`, `PlantFactoredClaimsOwed`, `ir.PlantFactoredOpsUnheld`,
  `ir.PlantFactoredCallsOwed`, `ir.PlantShapeOneClassOff`, `PlantShapeNetOff`.
- Owed: a witness for the folded rule, which no program built shows wrong without it (the exact demand holds the operation in ℤ
  whatever); a kept definition whose result is a table, a record or a sum (each inlined now); callbacks' bodies, not factored.
