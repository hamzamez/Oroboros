# Research: the sort's `ensure`, sorted under the comparator's law

2026-11-25. hamza: "Go ahead, always mathematical and algebraic, if the algebra points somewhere
better follow it", on the order proposed after ADR 0173's step 1: the `ensure` first, the law its
premise, `ensure law(c) ⇒ sorted(r)`, "a short research step on the loop invariants" before the
build. **Research, no decision; nothing built** when written; **decided** (hamza, 2026-11-25, ADR 0177),
decision 3 built ([bufinv](../gauntlet/results/bufinv-2026-11-25.md)); §3's locality proven, which
corrects its first statement; decision 2's procedure and decision 1's arrow built (ADR 0178,
[puresym](../gauntlet/results/puresym-2026-11-25.md)). Probes at d021c33b, their sources in the session's
scratchpad. Time limit: one working session, kept.

**The short version:**
- **The proof is a theorem once, not a proof per call** (§2). Per call, with the λ expanded, the
  law is never the premise that helps: an arithmetic comparator's order facts follow from its body
  directly, and an opaque one's (freq's `wcmp`, a loop) law cannot be proven at all; and each call
  would prove the sort's three nested loops again. Once, in the theory of a total preorder, c an
  uninterpreted symbol and its three laws the axioms, the law is exactly the theorem's interface:
  a call owes the three sentences (decided in 550 ms, sort-research §2) and gains "sorted". That is
  ADR 0035's "a library is a theory checked once; a use an instance", for a theorem.
- **So stage 4's procedure has its program after all** (§3). Proven once, the sequents speak of
  c(a[i], a[j]) with c uninterpreted, equal arguments giving equal values, and the axioms as
  ∀-hypotheses over c's arguments. Where the axioms make a **local theory extension**
  (Sofronie-Stokkermans 2005), instantiating them at the ground terms the sequent already holds is
  complete. **Proven** (§3.1), corrected: complete when the axioms are instantiated over every
  triple of c's ground arguments, c(x, y) a fresh unknown for every pair (Ψ-locality, Ihlemann,
  Jacobs and Sofronie-Stokkermans 2008); at the c-terms present alone it is not (a counterexample
  in three points). The procedure is Ackermann's congruence over c's applications, that
  instantiation, and the Omega test. sort-research §3's deferral reverses, its trigger met: a law whose proof needs
  x = y ⇒ c(x, ·) = c(y, ·).
- **A buffer written in a loop is the first gap** (§4), refused today ("a loop's invariant mentions
  b other than through its length"): the read-over-write axiom (McCarthy 1962) on each store,
  which the array property fragment already admits (Bradley, Manna and Sipma 2006).
- **The bottom-up merge's runs are outside Presburger arithmetic** (§5). The runs of width w start
  at multiples of w, and "w divides i" for a variable w is multiplication of variables, Peano's
  arithmetic, undecidable. The algebra's way out is a **ghost table**, the runs' starts, written
  beside the merge and erased (ε), its invariants linear: F\*'s and Dafny's ghost state, a value of
  the logic the computation carries and never prints (ADR 0049).

## 1. What the `ensure` says

For t sorted by c, a total preorder on t's values (sort-research §2), `r = sort.by(t, c)` is:
1. **sorted**: ∀ i, j ∈ 0..len(r) − 1 : i ≤ j ⇒ c(r[i], r[j]) ≤ 0, the pairwise form, since the
   adjacent form reads r[i + 1], not at its universal variable, and is outside the array property
   fragment (logic3-2026-11-20, binary search's `where`);
2. **a permutation**: bag(r) = bag(t);
3. **stable**: within a class of c's zero, t's order.

This note is about (1), the first stage of ADR 0173 item 4. As a conditional postcondition,
`ensure law(c) ⇒ sorted(r)`, it refuses no call: freq's comparator, whose law needs induction
(sort-research's step-2 finding), is accepted and gains nothing, where owing the law at the call
refused it.

## 2. Per call or once

**Per call.** `sort.by`'s comparator is a λ the static level expands (ADR 0102 P1), so the proof
runs where the call is, on the λ's body. Then:
- an arithmetic body, `x % 10 - y % 10`: each step's order fact about two reads follows from the
  body by Presburger arithmetic, so the law in the premise adds nothing;
- an opaque body, `wcmp(src, sp, u, v)`, a loop: the law cannot be proven at the call (two calls
  of a loop are two unknowns), so the conditional gives nothing;
- and every call proves the sort's three loops' invariants again, with the body's arithmetic in
  every sequent.

**Once.** The `ensure` is a theorem about `sort.by` for every c in the theory T≲ of a total
preorder: c a binary function symbol into ℤ, uninterpreted, with the axioms (A) sgn c(x, y) =
−sgn c(y, x), (T) c(x, y) > 0 ∧ c(y, z) > 0 ⇒ c(x, z) > 0, (E) c(x, y) = 0 ⇒ sgn c(x, z) =
sgn c(y, z). Proven once, at the definition, with c a symbol of the logic and never a value (the
logic never prints, ADR 0049), the code still expanded per call as today. A call then owes c ⊨
(A, T, E), three sentences over the λ's body (sort-research §2), and gains sorted(r). That is the
library as a theory checked once (ADR 0035), the parameter c its theory's signature, here for a
theorem in place of a representation.

**The algebra decides it**: once. Per call the law is never the premise that helps, and the cost
is the sort's proof at every call; once, the law is exactly the interface between the theorem
and its uses.

## 3. The theory of a total preorder is a local extension

Proven once, the sequents of the merge's invariants mention c(a[i], a[j]), c(b[k − 1], a[i]) and
the like: a function symbol applied to reads. Two things are needed:
- **congruence**: s₁ = t₁ ∧ s₂ = t₂ ⇒ c(s₁, s₂) = c(t₁, t₂), Ackermann's reduction over c's
  applications, as arrays.go already does for a table's reads;
- **the axioms**: (A), (T), (E) are ∀-hypotheses over c's arguments.

Instantiating a ∀ over an uninterpreted symbol's arguments is in general incomplete. But an
extension of a base theory by axioms is **local** when instantiating the axioms at the ground terms
of the problem is complete (Sofronie-Stokkermans, "Hierarchic reasoning in local theory
extensions", CADE 2005; Ihlemann, Jacobs and Sofronie-Stokkermans, "On local reasoning in
verification", TACAS 2008). (A), (T) and (E) are flat universal clauses whose variables all occur
under c, the shape the locality results are stated for, and the criterion is Sofronie-Stokkermans':
the extension is local iff every partial model, c defined on the ground terms only, embeds into a
total one. For a total preorder that is the familiar extension of a preorder on finitely many
points to all of X (adjoin each new point to a class, or between two). The proof follows, and
it corrects which ground terms.

### 3.1 The locality, proven

**Instantiation at the c-terms present is incomplete.** Let G have arguments a, b, d and c(a, b) >
0, c(b, d) > 0, c(d, a) > 0. Every instance of (A), (T), (E) whose c-terms are all among these three
is satisfied by them (no instance of (T) has both premises and its conclusion present, and (A)
pairs each with its reverse, absent). Yet G has no model in T≲: (T) at (a, b, d) gives c(a, d) > 0,
and (A) then c(d, a) < 0. The instance needs c(a, d), a term G does not have. So the partial model
c defined on G's terms does not embed into a total one, and the extension is not local in the plain
sense.

**The theorem.** Let G be a set of ground formulas over ℤ's linear arithmetic, the tables' reads and
c, and A the set of ground terms c is applied to in G. Let G′ be G with:
- c(x, y) for every (x, y) ∈ A², each a fresh unknown of the base theory;
- Ackermann's congruence over them, x = x′ ∧ y = y′ ⇒ c(x, y) = c(x′, y′);
- (A), (T) and (E) instantiated at every (x, y, z) ∈ A³.

Then G is satisfiable in T≲ iff G′ is satisfiable in the base theory.

*Proof.* (⇒) Every clause G′ adds is an instance of an axiom or of congruence, true in every model
of T≲. (⇐) Let M be a base model of G′, and V = {M(x) : x ∈ A}, finite. Define ĉ on V² by ĉ(M(x),
M(y)) = M(c(x, y)), well defined by the congruence instances; ĉ satisfies (A), (T) and (E) on V,
each instance at representatives being in G′.

*Lemma: a function ĉ on a finite V satisfying (A), (T), (E) has a rank r : V → ℤ with sgn ĉ(u, v) =
sgn(r(u) − r(v)).* Let u ∼ v iff ĉ(u, v) = 0. It is reflexive by (A) at u = v (a sign equal to
its negation is 0), symmetric by (A), and transitive by (E). By (E), sgn ĉ(u, w) depends only on
u's class, and by (A) only on w's. On the classes, ĉ > 0 is total between distinct classes by (A),
irreflexive, and transitive by (T): a strict total order on finitely many points, a chain. Let r
be the position in it. ∎

Extend r to ℤ by r(u) = max r + 1 for u ∉ V, and define c\*(u, v) = ĉ(u, v) on V² and sgn(r(u) −
r(v)) elsewhere. Then sgn c\* = sgn(r(u) − r(v)) on all of ℤ², and any such function satisfies (A),
(T), (E): it is the pullback of ℤ's order along r (sort-research §2). And c\* is ĉ on V², so it
takes exactly M's values at G's c-terms, not only their signs, which G's arithmetic over c's
values (c(a, b) + 1 > 0) needs. So M with c := c\* is a model of G in T≲. ∎

This is Ψ-locality (Ihlemann, Jacobs and Sofronie-Stokkermans 2008): complete instantiation at the
terms Ψ(G) = {c(x, y) : x, y ∈ A}, closed under the axioms, in place of G's own terms. The proof is
the embedding criterion with that Ψ, where the extension of a finite preorder to ℤ is the whole of
the embedding.

**The procedure**, for a sequent Γ ⊢ φ with c uninterpreted:
1. the reads Ackermannized and McCarthy's case split taken, as built (arrays.go), so A's terms are
   base terms;
2. c(x, y) for every pair of A, Ackermann's congruence over them;
3. (A), (T), (E) at every triple of A: |A|³ instances, 3 clauses each;
4. the Omega test on Γ ∧ ¬φ with those.

Cubic in |A|, bounded by the sequent's size; the merge's sequents read a run's head, the output's
last and an index's neighbour, so |A| ≤ 6 and 216 instances, inside arrays.go's schema budget of
4,096. **The planted faults** owed with the build: the instances only at the c-terms present, which
must leave c(d, a) ≤ 0 unproven from c(a, b) > 0 and c(b, d) > 0, the three-point cycle's
refutation, which the full instances prove; and congruence dropped, which must leave a merge step
unproven where a[i] = b[k − 1]. This is stage 4's procedure, its
program the sort's theorem, and sort-research decision 5's trigger met: the theorem's steps need
x = y ⇒ c(x, z) = c(y, z) with c no table.

### 3.2 The merge, measured: (T)'s instances pass the budget, and the rank is the way out

2026-11-26, the first merge (`merge(x, y, c)`, two sorted tables into a sorted one; the session's
scratchpad). Its invariant is the classic one, the written prefix sorted and below both
remainders. Proven once at the definition, its entry and every step were sequents of three kinds of
schema: the runs' sortedness and the invariant over the index sort, the laws over the element sort.
Instantiated in the hierarchy's order (the arrays first, then c's arguments, two sorts), each
`again` holds 17 to 26 element terms, so (T)'s |V|³ is 4,913 to 17,576 instances against the
budget of 4,096, in 44 sequents. (T) is not assumed, and the steps that need it fail.

The sorted copy, the merge's other half without (T), is proven once and runs; it is the step's
program. The merge needs a cheaper decision for the preorder, and the algebra has one.

**A total preorder is the pullback of ℤ's order along a rank** (§3.1's lemma, sort-research §2):
c obeys (A), (T), (E) on a finite set V iff there is ρ : V → ℤ with sgn c(u, v) = sgn(ρ(u) −
ρ(v)). So where every occurrence of c in a sequent is a comparison with 0, c(s, t) ⋈ 0, the
sequent over c and the laws is equisatisfiable with the sequent over a unary uninterpreted ρ,
each c(s, t) ⋈ 0 read as ρ(s) ⋈ ρ(t), and no law at all: transitivity is ℤ's own, decided by the
Omega test, and congruence on ρ is |V|². *Sound*: a model ρ gives c(u, v) = ρ(u) − ρ(v), which obeys
the laws and agrees on every sign. *Complete*: a model of the laws on the ground set's finitely
many values has a rank there by the lemma. *Its premise*: c only compared with 0. A sequent using
c's value otherwise (c(a, b) + 1) keeps the instances, since the ranks' differences are additive
and the laws' models are not.

**The trigger is the decision.** The procedure must know c's set is the preorders:
- **(a) `Preorder(S)`, the named set** ADR 0173 chose, `c ∈ Preorder(Int)`, with the laws its
  definition: the call owes them as today, and the definition reads c through its rank. It waits
  on the algebra of sorts (typevalues step 2: a set defined by a separation over a parameter), so
  the merge waits on it too. Recommended.
- **(b) the laws recognized in a `where`** by their shape, (A) and (T) over c: works now, but a
  list of shapes in place of a set the program names, and a law written another way
  (`c(u, v) > 0 ⇒ c(v, u) < 0`) is not recognized.
- **(c) a larger budget**: 17,576 instances of (T) per sequent, each a clause for the Omega test,
  where the copy already takes 28 s.

## 4. A buffer written in a loop

A merge writes b at k and its invariant speaks of b[lo, k): "the output prefix is sorted, and its
last is no greater than either run's head". Today an invariant may mention a buffer only through
its length (j.md §2.8; inv1, probed: *a loop's invariant mentions b other than through its length*).

A store is the function update b′ = b{k ← v}, and a read of it is McCarthy's axiom (1962):
b′[j] = (j = k ? v : b[j]). The array property fragment admits updates by exactly that reduction
(Bradley, Manna and Sipma 2006, §5): a read of a store chain becomes a case split over the stores'
indices, each case a read of the older version. Hoare's rule for the loop then runs with the
buffer's version as a loop variable, which after the state translation it is (ADR 0047). The
build is the formula translation reading through a store chain, and the invariant allowed to
mention the buffer's current version. Its first programs, each smaller than the sort:
- **the squares**: `b[0, i)` holds j²;
- **the insertion sort's prefix**: `b[0, i)` sorted, a comparator given, per call first;
- **one merge**: two sorted runs into a sorted output, with its contract.

## 5. The runs are outside Presburger

Bottom-up, the runs at width w start at 0, w, 2w, …: the invariant between passes is "every run
[s, s + w) with w | s is sorted", and w | s for a variable w is not Presburger. Presburger
arithmetic has divisibility by constants only; with multiplication of variables it is Peano
arithmetic, undecidable (Gödel; for the existential fragment, Matiyasevich). So the run structure
cannot be stated in any fragment the procedures decide, however the loop is written: the pass's
`lo` stepping by 2w is the same multiplication.

Three ways:
- **(a) a ghost table** (recommended). A table rs of each position's run start, written beside the
  merge (`rs[k] := lo` over the merged run, O(n) per pass) and **erased**: a value of the logic
  that the computation carries, never printed (ADR 0049's two languages; F\*'s `Ghost` effect and
  `erased`, lowstar-lessons §2; Dafny's ghost variables). The invariants become linear: runs are
  the classes of rs, ∀ i, j : i ≤ j ∧ rs[i] = rs[j] ⇒ c(a[i], a[j]) ≤ 0, the array property
  fragment's, its reads at the universal indices. The erasure checked: ε removes every ghost
  statement, and W-rule-style a check that no ghost value reaches IR_P (the new W-rule of
  logic-research §7).
- **(b) the runs as computed data**: the same table kept in the computation. *Against*: a store per
  element per pass that no answer reads, a cost the program pays for a proof.
- **(c) an algorithm with linear invariants**: insertion sort, whose invariant is the prefix.
  *Against*: O(n²), and the library's speed (sort-research §5.2) is the reason it exists.

A recursive `spec` of the top-down merge sort and a refinement proof (stage 5) is a fourth way,
heavier than (a) by a refinement relation between two algorithms.

## 6. Decisions for hamza, and the order of building

1. **The theorem once** (§2): `sort.by`'s `ensure` proven at the definition in the theory of a
   total preorder, c uninterpreted, the law the interface a call owes. Recommended.
2. **Stage 4 as a local extension** (§3): Ackermann's congruence over every uninterpreted
   application, the theory's axioms instantiated at the ground terms, the Omega test. Recommended;
   it replaces Nelson–Oppen in logic-research §4.4.
3. **A buffer's invariant through its stores** (§4): McCarthy's read-over-write, the array
   property fragment's updates. Recommended, and needed by any sort's proof.
4. **Ghost state for the runs** (§5 (a)): a logic-level table the computation writes and ε
   erases, with a check that none survives; a new construct, its spelling and its ADR. Recommended
   over (b) and (c).

The order, each a program with its planted faults and its book section:
1. **a buffer written in a loop with its invariant** (decision 3): the squares; the insertion
   sort's prefix sorted, per call;
2. **one merge's contract** (decisions 1–2): `merge` with `where` its runs sorted and `ensure`
   its output sorted, proven once for c in T≲; a call owing c's law;
3. **the runs, by a ghost table** (decision 4), and `sort.by`'s `ensure`;
4. **binary search after the sort**, its `where` given by the `ensure` (the plan's program).

## 7. Not here

- The permutation and stability (§1's (2), (3)): multisets, BAPA or count functions, after.
- A comparator's law proven by induction (freq's `wcmp`, the lexicographic order): stage 5.
- The plain sort by proof (ADR 0173 item 3): a realization chosen by proof for a library
  definition, after this.

## References

- Bradley, A., Manna, Z. and Sipma, H. "What's decidable about arrays?" VMCAI 2006.
- Ihlemann, C., Jacobs, S. and Sofronie-Stokkermans, V. "On local reasoning in verification."
  TACAS 2008.
- Leino, K. R. M. "Dafny: an automatic program verifier for functional correctness." LPAR 2010
  (ghost variables).
- Matiyasevich, Y. "Enumerable sets are Diophantine." 1970.
- McCarthy, J. "Towards a mathematical science of computation." IFIP 1962 (read over write).
- Sofronie-Stokkermans, V. "Hierarchic reasoning in local theory extensions." CADE 2005.
- Swamy, N. et al. "Dependent types and multi-monadic effects in F\*." POPL 2016 (`Ghost`, `erased`).
