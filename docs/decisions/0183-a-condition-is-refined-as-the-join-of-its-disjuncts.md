# 0183 — A condition is refined as the join of its disjuncts, and a proven invariant is assumed at its loop's head

Date: 2026-11-27
Status: Accepted (hamza, 2026-11-26, on the wrong answer templates-2026-11-26 found: "Split, then
fix", the fix ahead of the plan). Amends the decision's guard rule (refinements.md §3a, the IR's
`cond`, L10) and [ADR 0145](0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)
item 1's `invariant` (Hoare's rule, now the IR's too). **Built**:
[disjuncts-2026-11-27](../../gauntlet/results/disjuncts-2026-11-27.md).

## Context

The decision refines each arm by its guard: a comparison narrows its operands, `a ∧ b` holding gives
both, `a ∨ b` failing both negations. For `if a { Y } else { b }` it took Y's value to be the first
yield of Y, through a branch. For `m > 0 && (x < 10 || x > 20)`, lowered as `if m > 0 { x < 10 ? true
: x > 20 } else { false }`, that first yield is `true`, so the failure was read as ¬(m > 0). A live
arm was proven dead, its values ⊥, and its table typed bytes: f(1, 15) printed 232 on windows and −24
on the JVM where it is 1000, and Go's code did not compile (templates-2026-11-26). Twelve corpus
programs were proven through that reading. They were ten windows programs that read text, through
`lib/os/windows.oro`'s `repair`, and Go's `os/wc` and `wc-nested`, whose tail arm
`how == 0` was read as dead.

## The derivation

1. **An arm's value is its yield.** An arm ending in a branch c ? Y₁ : Y₂ has no one value. It
   holds iff (c ∧ Y₁) ∨ (¬c ∧ Y₂), and that is a disjunction.
2. **The best box of a disjunction is the join of its disjuncts' boxes.** α of a Galois connection
   preserves joins: α(X ∪ Y) = α(X) ⊔ α(Y) (Cousot and Cousot 1979). So each disjunct is refined
   alone. A disjunct refined to ⊥ is no execution and drops out, one left is applied exactly, and
   of two, a value is narrowed to the hull of what each says of it. `a ∧ b` is `a ? b : false`,
   whose second disjunct is empty by its form. The conjunction's old rule is the case of one live
   disjunct.
3. **A difference is a coordinate of the box.** n − k < 4 says nothing of n or of k alone. The
   zone domain (Miné 2001) keeps x − y, and a guard x rel y, or (p − q) rel c, states an entry. The
   decision kept such entries for an entry's `where` (ADR 0148) and for a π's own guard. A
   condition's refinement now records them too, scoped to the arm, and joins them as it joins
   values. Only the pairs some subtraction reads are kept.
4. **An arm holds every enclosing arm's condition.** A case's arm i is Dᵢ = Pᵢ ∧ ¬P₁ ∧ … ∧ ¬Pᵢ₋₁
   (ADR 0162), over immutable values. Refining one conjunct at a time is not the box of the
   conjunction: ¬P₁ refined before Pᵢ is known keeps a disjunct that Pᵢ empties. So each enclosing
   condition is refined again under the arm's own. This is Granger's local decreasing iteration
   (1992); each step is sound, and one step is taken. It is taken only for a condition whose
   refinement joined two live disjuncts, where the arm's own refinement narrowed a place those
   disjuncts read, since only there can it empty one.
5. **A proven invariant is a theorem about every head.** Hoare's rule proves I at entry and kept
   by every `again`. So I holds of the loop's variables wherever the body begins, and the decision
   may assume it there as the refinement layer does. Only the mark labelled proven is assumed. An
   undecided one is lowered too, by the range decision among others, and assuming it would take
   for granted what is still owed. Of its conjuncts, only comparisons of linear terms are assumed.
6. **And two premises the sound reading exposed.** A host's `ensure` relating a result to an affine
   term, File.segment.Read's n ≤ len(p′) − lo, is the term's interval image, since + and − are ℤ's.
   And a proven ascription `the T x` with T ⊆ S ∩ U is a point where the residue maps between the
   two words are the identity, so word selection converts the operand there freely. Before, a u64
   reached a signed loop variable and W5 refused a correct program.

## Decision

1. The decision refines by c ? A : B having a value as the join of (c ∧ A) and (¬c ∧ B). A disjunct
   whose arm never yields that value, by its form, costs nothing (`branchCond`, `joinDisjuncts`).
2. A comparison's refinement records its difference in the zone, on the arm, for the pairs some
   x − y reads; `relSub` reads it as it reads an assumption's (`condDiff`, `noteDiff`).
3. An arm refines again by each enclosing condition whose refinement was a join, where its support
   meets the arm's own refinement (`arm`, `pending`).
4. A proven invariant's linear conjuncts are lowered as `assume` at the head of the loop its mark
   encloses: through a build's or a let's body, matched by the λ's text, bound to the loop's
   trailing variables (the loop carries what it writes first).
5. A component `ensure`'s affine term is read by interval arithmetic. A proven ascription inside
   S ∩ U converts its operand.
6. Go's `os/wc` and `wc-nested` state their invariant, `k <= n`, and `wc-nested`'s rune loop
   states `kk <= n` under `where k <= n`. `repair` states `0 <= i && 0 <= s && s <= i`.

## Why not

- **Refuse the twelve programs**: each is correct, and its proof is in reach of the box once the
  box is read soundly. A refusal is owed only where the algebra has no proof.
- **The powerset domain, disjunctions carried to the arm** (Cousot and Cousot 1979's disjunctive
  completion, trace partitioning): exact, and exponential in a case chain's length. Granger's
  iteration recovers the exactness a chain's later guard gives, at one more refinement per
  enclosing lossy condition.
- **Re-apply every enclosing condition at every arm**: measured 2.1 s against HEAD's 1.0 s on
  `tokenize` on windows. A condition whose refinement took no join is its conjuncts' own, and
  re-applying it cannot empty a disjunct.
- **Derive `k ≤ n` without the program stating it**: a relational loop invariant needs a relational
  widening (octagons, polyhedra). The program states what it believes, and Hoare's rule proves it
  (j.md §2.8). The analysis grows when a program names a refusal, and this one names none once
  the invariant is written.
- **A claim `t ∈ 0..3 = n − k` in wc**: it consents to the claim's set, which the logic proves,
  but the decision still reads n − k as [−65539, 65536]. The invariant is the fact itself.

## Consequences

- The witness prints 1000 on four targets. Each value an execution defines lies in its fact
  (`TestAnArmsValueIsItsYield`), with a planted fault for each rule.
- The twelve programs compile, `status-win`'s two definitions are now kept as functions (their
  arguments proven), `shortcircuit-win`'s loop is proven to terminate, and the book's ledger
  without `cap_in` is accepted on JavaScript too (chapter 20.7).
- Compile time rises 1.08–1.39× on the programs measured, serial and warm (disjuncts-2026-11-27).
