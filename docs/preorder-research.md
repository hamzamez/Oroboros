# Research: `Preorder(S)`, the rank, and the algebra of sorts it needs

2026-11-26. hamza, on the merge's wall (sorted-research §3.2): "Preorder(S) named", over recognizing
the laws in a `where` and over writing the assessment first. **Research; decided (hamza, 2026-11-26: "Agreed to all three") and built: ADR 0180,
[preorder-2026-11-26](../gauntlet/results/preorder-2026-11-26.md), the merge owed its cost.** Originally: nothing
built. Probes at c5dfaab1, their sources in the session's scratchpad. Time limit: one working
session.

**The short version:**
- **The rank's license is a theorem, not a name** (§2). The rank reading of c is sound exactly when
  c's claims imply the axioms of a total preorder, φ ⊨ T≲. The logic proves that itself, once per
  definition, with c a symbol, whatever φ is named or however it is written. So the procedure keys
  on a proof, the name `Preorder(S)` is the program's abbreviation, and option (b) as I put it, the
  laws recognized by their shape, was the wrong reading of "recognize": a derivation needs no list.
- **Three pieces of surface, two specified already** (§3). A separation over an arrow (a reader
  change); a set-valued function `set F(x̄) = e` for any set expression e (j.md §2.2, ADR 0064 item
  7, specified and not built: the reader takes `set F(m) = set { … }` for a variant); and
  `lib/order.oro` defining `Preorder(S)`.
- **The rank** (§1, proven in sorted-research §3.1): where c occurs only compared with 0, each c(s,
  t) ⋈ 0 is ρ(s) ⋈ ρ(t) for a unary uninterpreted ρ, and no law is instantiated: the merge's 17,576
  instances of (T) become |V|² congruences of ρ.

## 1. The rank reading

T≲ is ℤ with a binary c and the axioms (A) sgn c(u, v) = −sgn c(v, u), (T) c(u, v) ≤ 0 ∧ c(v, w) ≤ 0 ⇒
c(u, w) ≤ 0 ((E) follows from these two). For a ground sequent Γ ⊢ ψ in which **every occurrence of c
is an atom c(s, t) ⋈ 0**, ⋈ ∈ {<, ≤, =, ≥, >}, let Γ^ρ ⊢ ψ^ρ replace each by ρ(s) ⋈ ρ(t), ρ a fresh unary
symbol, and drop the axioms. Then Γ ∧ ¬ψ is satisfiable in T≲ iff Γ^ρ ∧ ¬ψ^ρ is satisfiable with ρ
uninterpreted:
- (⇐) a model's ρ gives c(u, v) := ρ(u) − ρ(v), which obeys (A) and (T) and has every sign Γ^ρ fixed;
- (⇒) a model of T≲ restricted to the finitely many values of the sequent's terms has a rank there
  (sorted-research §3.1's lemma), which is ρ.

The premise is necessary: ρ(u) − ρ(v) is additive, c is not, so a sequent reading c's value (c(a, b)
+ 1 > 0, or (A) itself as `c(u, v) == -c(v, u)`) keeps the instances. The laws, as hypotheses, are
dropped: they are T≲'s axioms, true of every ρ-model.

Cost: congruence of ρ, quadratic in the element terms; transitivity is ℤ's, the Omega test's own.

## 2. The license: φ ⊨ T≲, proven

A pure arrow's parameter c carries claims φ(c): its codomain and the `where` conjuncts that mention
c (a separation's predicate is one, x ∈ {x ∈ S : φ} being x ∈ S where φ). The rank reading may be
used in a definition's sequents **when φ(c) ⇒ (A) ∧ (T) is valid**, c a symbol: then every c the
definition admits is a total preorder, and the rank reading assumes only consequences of φ,
equisatisfiably (§1).

That implication is a sentence of the logic built here: with φ ∋ the laws written as in max3, it is
proven by the instances of §3.1 at the axioms' own Skolem constants, in a sequent of three element
terms, once per definition. A φ that implies the laws differently (`c(u, v) > 0 ⇒ c(v, u) < 0` and
the strict (T)) is proven the same way. A φ that does not imply them gets no rank, and the instances
as today.

**Why a proof and not the name.** A name is a promise the compiler cannot check unless it proves
what the name means, which is this proof. Keyed on a name, a library defining `Preorder(S)` wrongly
(a law missing) would make the reading unsound; keyed on the proof, it is refused the reading.

## 3. The surface

1. **A separation over an arrow**: `set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : φ }`. The arrow is a set
   (ADR 0178), so it is a set expression; the reader reads it in a separation's set position as at a
   binder. At a binder, x ∈ {x ∈ A : φ} is x ∈ A where φ, as today for every separation.
2. **A set-valued function**, `set F(x̄) = e` for any set expression e (j.md §2.2: `fn F(x̄)
   (subsets(any)) { e }`, ADR 0064 item 7). Its application at a binder is δ, the abbreviation
   unfolded (Padoa: a definition is eliminable), so `c ∈ Preorder(Int)` is the separation with S :=
   Int. Today the reader reads `set F(m) = …` as a variant, refused unless its right side is tags;
   it is told apart by the right side, a union of tags or not.
3. **`lib/order.oro`**:
   ```
   pub set Preorder(S) = set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure :
       (∀ u ∈ S : ∀ v ∈ S : c(u, v) == -c(v, u)) &&
       (∀ u ∈ S : ∀ v ∈ S : ∀ w ∈ S : c(u, v) <= 0 && c(v, w) <= 0 ⇒ c(u, w) <= 0) }
   ```
   and `sort.by(t, c ∈ order.Preorder(V))`, where V is t's element set (`elems(t)`).

## 4. Decisions for hamza

1. **The rank keyed on the proof φ ⊨ T≲** (§2), the name the program's abbreviation. Recommended;
   it refines "Preorder(S) named": the name stays, and soundness does not rest on it.
2. **The set-valued function built** for any set expression (§3.2), as j.md specifies, told apart
   from a variant by its right side.
3. **`Preorder(S)` in `lib/order.oro`** (§3.3), the merge and `sort.by` written with it.

The order: the separation over an arrow and `set F(x̄)` (the surface, a book section in chapter 17
or 11); the license and the rank (the merge proven once, the test of §1's equisatisfiability both
ways with faults: the rank applied where c's value is read, and the license not proven); then
`lib/order.oro` and the merge in the library.

## 5. Not here

- A set-valued function's parameter as a value (`set Above(m) = set { k ∈ Int : k >= m }`): the
  same construct, its unfolding substituting a value; built with §3.2 if it costs nothing more.
- The algebra of sorts' operators, ∪ ∩ ∖ on separations (typevalues §10): no program asks.
- The merge's run table (ADR 0177 item 4), after the merge.
