# An entailment is a function of its question

Date: 2026-11-28. hamza: "go ahead with D, always mathematical and algebraic", proposal D of
[rendercost-research.md](../../docs/rendercost-research.md): the refinement layer's loop invariants,
24% of a render build.

## Measured first

One render build (windows, instrumented, the instrument removed):

| | |
|---|---|
| loop-invariant searches (Houdini, `loopInvariants`) | 522, **4** answered by their memo (`refineMemo.houdini`, keyed on the facts at the loop, which vary) |
| entailment questions (`facts.entails` → `entailsFM`) | **114,529**, of which **94,508 (82.5%)** a question asked before |
| time in them | 12.8 s of the build's 46.7 s (the machine slow that afternoon, about 2.8×) |

So the repetition is not in the searches, each a different loop or fact set, but one level down: each
search tests its candidates by entailment, and the same question recurs.

## The algebra

`entailsFM` decides Γ ⊢ g ≤ 0 reading only Γ's inequalities and equations (`f.le`, `f.eq`, through
`substituted` and `substitute`) and the goal: no other field of the fact set and no planted fault
(linear.go's switches act where a linear term is built, before any question). So its answer is a
function of the question (le, eq, g), and a table of it is exact (`emit/entailmemo.go`, behind
`facts.entails`; the entailment log, a measurement that records every question, bypasses it).

**The key.** 128 bits, `hash/maphash` under two independent seeds:
- each inequality in its order (the list is the procedure's input as it stands);
- the equations as a **multiset** of (name, term) pairs, summed mod 2⁶⁴, so no name is sorted;
- the goal;
- each term by a multiset hash of its (variable, coefficient) pairs and its constant,
  Σ H(v, c) + H(konst) mod 2⁶⁴ (Clarke et al., "Incremental multiset hash functions", 2003), the same
  whatever order its map yields, **kept on the term**: a term is changed only while it is built (a
  fresh `clone`, `combine`, `normalizeRow`), never once stored.

The table is the process's (a pure function needs no scope), cleared past 2²⁰ entries.

## Witness

`TestTheEntailmentMemoChangesNoAnswer` (ir) compiles the gauntlet's native programs on Go and windows
and K(ℕ\*)'s add, mul, sub and render with every hit decided afresh as well (`PlantEntailMemoChecked`,
which also recomputes every kept term hash, so a term changed after it was hashed counts as a
mismatch): **117,831 answers from the table, every one its recomputation**. Planted: the equations out
of the key, and 186 answers differ.

## What failed first

- **The key printed every term.** The first key hashed `linear.String()` of every inequality and
  equation at every question: the profile put 6.6 s of the table's 8.2 s in `entailKey`, 6.0 s of it
  in `String`, and `entailsFM` itself at 1.6 s; render's build was 1.15× faster, against a bound of
  about 1.3×. A term's canonical form is a function of the term, so it is hashed once and kept, and
  by a multiset hash so that nothing is sorted.

## Measured after

render's build, each form in its own process, interleaved, three rounds (the body memo on in both):

| | round 1 | round 2 | round 3 |
|---|---|---|---|
| the table off | 46.0 s | 46.0 s | 45.7 s |
| the table on | 31.7 s | 31.6 s | 32.3 s |

**1.45× on render's build**, on top of the body memo's 1.55× (bodymemo-2026-11-28).

**The full check** passes every step, emission byte-identical (924 runs, 14,575 of 14,627 operations,
1,936 of 2,239 loops), in **15 min 4 s** (18 min 14 s with the body memo alone, 16 min 23 s with the
instance memo; incremental runs on a machine whose speed changed through the day, so no comparison of them
is a measurement, and the first from scratch to cover these memos is targetleak-2026-11-28's); the compiler step's longest group 12 min 58 s; the emission sweep's median compile
noted at 1.02× the table (1.09× the run before, 1.38–1.48× before the memos), a hint for `-timing`.

## Not done

- Houdini's own memo answers 4 of 522 searches: keyed on the facts at the loop, which differ search to
  search. Whether a search's answer depends on all of them (a cone, as the body memo's) is the next
  question there, measured first.
- C, fewer whole-function analyses.

## Paid and bought

| | |
|---|---|
| compile time | render's build 1.45×, the witness's corpus 154 → 113 s |
| run time, code size, emitted text, proofs, refusals | none: every answer its recomputation; emission byte-identical (the check) |
| compiler lines | `emit/entailmemo.go` +200, `emit/linear.go` +4 (the kept hash), `emit/entaillog.go` +5 |
| a rule made less general | none |
| owed | Houdini's memo's key; C |
