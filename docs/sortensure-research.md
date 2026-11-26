# Research: `sort.by`'s `ensure`, what a call owes, and a comparator's domain

2026-11-26. The plan of [assessment-2026-11-26](assessment-2026-11-26.md) §5, item 2's last piece,
after the merge ([merge-2026-11-26](../gauntlet/results/merge-2026-11-26.md)). **Research; decided
(hamza, 2026-11-26: "(A) Law at parameter", decisions 2 and 3 "Both"), ADR 0181; nothing built.** Probes at e00f840e, `lib/sort.oro` copied with its parameter changed,
in the session's scratchpad. Time limit: one hour.

**The short version:**
- **Three questions the decisions leave open** (§1): what a call owes when its comparator's law
  cannot be proven (freq's), which values the law ranges over, and the run table, which is decided
  (ADR 0177 item 4) and only built.
- **Owing the law refuses freq, measured** (§1): with `c ∈ order.Preorder(Int)` at `sort.by`, the
  book's `by-digit` and the differential's `sort-by` compile (their `x % 10 - y % 10` proven a
  preorder over ℤ in about 2 s), and freq is refused at the call: `wcmp` is a loop whose laws need
  induction, and its body reads `sp[u]`, a word index, where the law ranges over every integer.
- **freq's comparator is a pullback** (§2): wcmp(u, v) is the lexicographic order on Σ\* at
  word(u), word(v), and the pullback of a total order along any function is a total preorder, a
  theorem. Where the order on strings is an operation with its laws stated once, as plan item 5
  makes equality, the call proves the laws by instantiating that order's at the ground terms, the
  arrow machinery of ADR 0178 unchanged.
- **The rank over a narrower domain has a sound translation** (§3): guard each rank literal by
  membership, c(s, t) ⋈ 0 read (s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈ ρ(t) where it is assumed and
  s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t) where it is owed; over ℤ the guards are true and it is ADR 0180's.
- **Recommended**: (A) the law at the parameter over the table's element set, `sort.by(t ∈
  Array(S), c ∈ order.Preorder(S))`, freq refused until its comparator is a pullback of the
  string order (a step of plan item 5), or (B) freq's call kept by a second entry with no law and
  no `ensure`; (C), a conditional `ensure`, is the weakest algebra (§4).

## 1. What is open, and what was measured

ADR 0177 decision 1: the `ensure` proven at the definition, c a symbol, "a call owing c's three
laws and gaining sorted(r)". sortby-2026-11-25 had found the cost: freq's `wcmp` is a loop, its law
needs induction (stage 5), so owing the law refuses freq. sorted-research §1 offered the conditional
`ensure law(c) ⇒ sorted(r)`, refusing no call. The two were never reconciled.

The probe (`sort.by(t ∈ Array(Int), c ∈ order.Preorder(Int))`, every caller compiled for Go):

| caller | comparator | verdict | time |
|---|---|---|---|
| book `by-digit` | `x % 10 - y % 10` | accepted, (A) and (T) proven over ℤ | 2 s |
| differential `sort-by` | `x % 10 - y % 10` | accepted | < 1 s |
| `freq`, first sort | `wcmp(src, sp, u, v)`, a loop | refused: "sort.by requires ∀ u ∈ `Int` : ∀ v ∈ `Int` : loop …" | 4 s |
| `freq`, second sort | `dcount(dt, v) - dcount(dt, u)` | not reached | |

Two causes for freq, and either refuses it: the law over **every integer**, where `wcmp` reads
`sp[u]` defined only for u a word index; and the law of a **loop**, lexicographic order, which the
procedures prove only by induction.

## 2. freq's comparator is a pullback of an order

wcmp(u, v) compares word(u) and word(v), two byte strings, lexicographically: wcmp = lex ∘ (w × w),
w : 0..nw − 1 → Σ\*. **For any function f : X → Y and total preorder ≤ on Y, x ≲ x′ :⇔ f(x) ≤
f(x′) is a total preorder on X** (the pullback; Davey and Priestley, ch. 1). So (A) and (T) for
wcmp are lex's (A) and (T) at w(u), w(v), w(w): ground instances, no induction.

The logic has this machinery already (ADR 0178): a pure function symbol, its laws quantified
hypotheses instantiated at the sequent's argument terms. What it lacks is lex as a symbol with laws:
wcmp is a loop the program wrote. Plan item 5 derives equality for every first-order sort from its
construction (Σ\*, products, sums, tables); **the order is the same derivation**, lexicographic on
Σ\* and on tables, its laws stated once with the operation and proven once (or believed with
evidence where a host's compare realizes it, ADR 0145 L5). freq would then write
`fn(u, v) { compare(word(u), word(v)) }`, its law owed and proven at the call, and its loop gone.

## 3. The rank over a narrower domain

ADR 0180 reads the rank only where c's arrow ranges over ℤ: on a narrower S, a value the sequent
applies c to may lie outside S, where the laws promise nothing. The derivation's lemma holds on S:
for the finitely many values of S a ground sequent holds, c obeys (A′) and (T) there iff sgn c(s,
t) = sgn(ρ(s) − ρ(t)) for some ρ on them. So the reading is sound where both arguments are in S,
and the membership is the guard:

- a hypothesis c(s, t) ⋈ 0 is read **(s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈ ρ(t)**, weaker, so sound;
- a goal c(s, t) ⋈ 0 is read **s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t)**, stronger, so sound;
- over ℤ both guards are true and it is ADR 0180's reading. By polarity in a formula, as the
  logic's quantifiers are already taken (ADR 0145).

In `sort.by` every application is to a read of a or b, so each guard is a table's element set,
`a ∈ Array(S)` (ADR 0170), kept by every store of an element of t. One snag: b is zero-filled,
and 0 ∈ S only where S holds it; b filled as a copy of t instead costs one pass's copy, or the
invariants read b only over its written prefix, which they do.

## 4. The choices

- **(A) The law at the parameter, over t's element set** (recommended): `sort.by(t ∈ Array(S), c ∈
  order.Preorder(S))`, the rank guarded (§3). Every arithmetic comparator proven at its call;
  freq refused until its comparator is a pullback of the string order (§2), a step of plan item 5,
  which then removes freq's loop too. *Against*: freq refused between the two steps; `sort.by`
  takes a set parameter S, a definition over sets (ADR 0066), whose instances the static level
  makes per call.
- **(B) Two entries**: `sort.by(t, c)`, any comparator, no law and no `ensure`, as today; and
  `sort.sorted(t, c ∈ order.Preorder(S))` with the `ensure`, one body written once and instantiated
  by each. *Against*: two names for one function, the difference a promise; a body shared by two
  definitions with different claims needs the claims-free one to be the other's instance.
- **(C) The conditional `ensure`**, law(c) ⇒ sorted(r), no call refused. *Against*: Hoare logic's
  {law} body {sorted} beside {true} body {safe}, two proofs of the body with different hypotheses:
  the invariants need the law, the index obligations must not use it, and the refinement layer
  decides both with one set of facts. The weakest algebra of the three: a law as a hypothesis of
  the claims and not of the computation is a third kind of premise the language has no word for.
- **(D) freq's law by induction** (stage 5, recursive `lemma`): the plan's logic stages 4–6, later.

**The run table** (ADR 0177 item 4, the words audit's decision 4) is the same under every choice: a
`var rs` of run starts written beside the merge, its invariants linear, and dead-buffer
elimination, a new IR transformation built with it, erasing it because no answer reads it.

## 5. Decisions for hamza

1. **What a call owes**: (A) the law at the parameter, freq waiting on the string order, (B) two
   entries, or (C) the conditional `ensure`. Recommended: (A).
2. **The rank over S** (§3): the guarded translation, so the law may range over t's element set.
   Recommended, needed by (A) and by (B) for freq's indices.
3. **The order on strings as an operation with its laws** (§2), derived with equality in plan
   item 5, freq's `wcmp` its first program. Recommended, after (1).

## 6. Not here

- A permutation's `ensure`, bag(r) = bag(t), and stability: sorted-research §1's (2) and (3).
- Binary search after the sort (plan item 7), which waits on the `ensure`.
