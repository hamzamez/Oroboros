# What a table's rows hold: the affine hull of a store's row (plan item 7)

Date: 2026-12-06. Plan item 7 of assessment-2026-12-06 (hamza, 2026-12-06: "put in the plan list, to be built when the algebra
says"): two proofs the old refinement layer made and the evaluator's prover does not, found retiring the old layer's tests
(emitstaged-2026-12-06, reducerdel-2026-12-06 §4c):

- **a relation between a table of pairs' columns at one index**: `sp[w] := (w, w + 1)` in a loop over w gives
  `sp[0][1] - sp[0][0] = 1`, and `a[sp[k][1] - sp[k][0]]` into a table of two is proven;
- **a per-index content fact**: `b[i] := i` in a loop over i gives `b[3] = 3`.

This note says what they are, why the prover lacks them, what the literature decided, and the one construction that gives both.

## 1. What is asked

A table of pairs is a product of tables by currying (products.md), and on the IR one table of stride 2: element k's component
j is at 2k + j (the evaluator's `interleave`). So both facts are of one shape. For a table t of stride s, written in a loop
whose row variable w moves by one, the rows written so far satisfy

    ∀ k ∈ [lo, w) : L(t[s·k], …, t[s·k + s − 1], k) = c                                              (R)

with L linear. The pair is s = 2, L = e₁ − e₀, c = 1; the content fact is s = 1, L = e₀ − k, c = 0.

## 2. Why the prover lacks it: the array property fragment's boundary

The prover's table candidates (`ir/content.go`, `tableCands`) are ∀ k ∈ [0, n) : l(t[k], x̄) ≥ 0 over the loop's variables x̄.
The quantified index stands only as one read's subscript. That is the array property fragment of Bradley, Manna and Sipma
(VMCAI 2006): an index variable appears in the value formula only as a[i], never offset (a[i + 1]) and never in arithmetic
(a[i] = i), the restrictions they show their decidability rests on (extensions of either kind are undecidable in general). (R) is outside it twice: its rows are
reads at s·k + j, and its L may read k.

The decidable extension that holds (R) is Habermehl, Iosif and Vojnar's logic of integer arrays (FoSSaCS 2008, "What else is
decidable about integer arrays?"): ∀-formulas whose index guards are difference and modulo constraints and whose value
constraints are difference constraints over array terms a[i + c] and index variables. Both of item 7's facts are difference
constraints (e₁ − e₀ = 1, e₀ − k = 0) over offset reads in one residue class. Its decision procedure goes through flat counter
automata. We need none of it, by §4: the prover never decides a formula with (R) quantified in its goal. It assumes (R) where
Houdini proved it, and instantiates it.

## 3. The construction: the affine hull of a row

Let the loop body store row w of t, `t[s·w + j] := vⱼ` for j ∈ 0..s − 1, each vⱼ a linear term over the loop's variables x̄
(w among them). Consider the affine map

    ρ : x̄ ↦ (v₀(x̄), …, v_{s−1}(x̄), w)  ∈ ℤ^{s+1}.

Its image's affine hull is the set of (e, k) on which every affine relation holding at every reachable state holds. The
relations are the left kernel of ρ's linear part: the forms λ with λ · (∂ρ/∂x̄) = 0, each with c = λ · ρ(0). That is exactly
what the prover computes for its loop variables' steady relations (`kernel(steady)` in `ir/invariant.go`'s candidates), over
the moves; here it runs over the row. Each kernel form gives a candidate (R), and Houdini (Flanagan and Leino, FME 2001)
keeps the greatest inductive subset, as it does for every candidate now:

- **initial**: at the loop's entry, w = lo, and [lo, lo) is empty, so (R) holds vacuously;
- **preserved**: from (R) at w and the store of row w, (R) at w + 1. For k < w, row k is untouched, since each store index
  s·w + j differs from s·k + j′ when k < w and 0 ≤ j, j′ < s (linear, decided). This is McCarthy's read over write, as the
  prover's `keeps` already reads a candidate through a store. For k = w the row is (v₀, …, v_{s−1}), and L(v̄, w) = c is
  λ · ρ(x̄) = c, an identity of the kernel. So a kernel form is inductive whenever the row's stores are all in the body's
  one path; a store under a condition is a join of rows, and the kernel is of the join's hull (the intersection of the arms'
  kernels).

Where (R) is used: at a read t[s·κ + j] after the loop, with κ a term the query holds, (R) is instantiated at k = κ under the
guard lo ≤ κ < w_exit. That is Theorem A's instantiation (logic3-2026-11-20), over the index terms present, and an instance of
a valid ∀ is valid. Nothing is decided that the prover does not decide now.

## 4. What it costs, and what is not built

- Candidates: a kernel of an (s + 1) × |x̄| matrix per stored table per loop, s at most a record's width. It is the same
  elimination as the loop variables', so no new procedure.
- Checking: one `keeps` per candidate, as now. The candidates' budget (60 a loop) bounds it.
- Not built: (R) over a table written in a decreasing loop (the window is (w, hi], symmetric); rows written by two loops
  in sequence (the second loop's hull meets the first's facts at its entry); a relation between two tables at one index
  (`a[k] + b[k] = n`), the same kernel over the stores of both, the first trigger a program with two tables written in
  step. Each is the same construction over a wider ρ, waiting for a program.

## 5. Witnesses (built, rows-2026-12-06)

- `TestARowsRelationHolds`: the pair program, `(w, w + 1)` stored and `a[sp[k][1] − sp[k][0]]` into a table of two, proven;
  its twin `(w, w + 2)` refused; `b[i] := i` then `a[b[3]]` under `len(a) == 4`, proven, and `b[i] := i + 1` refused.
- The planted fault `PlantRowHullOff` takes no row candidate, and each proven program is refused; a second,
  `PlantRowStoreUnread`, keeps a candidate without its preservation, and the false twin's (R) is believed, the wrong-answer
  shape the check must catch.
- The record facts the old layer made across a record's fields at one index are this with s the record's width, its fields
  its columns. The same witness carries a table of records.
