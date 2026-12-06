# Legality per instance, representation per shape: the factoring before the passes

Date: 2026-12-06. hamza, the same day: "go ahead. always mathematical and algebraic", on route 2 of
[slowcompiles-2026-12-06](../gauntlet/results/slowcompiles-2026-12-06.md): the passes' fusion as a factoring done before the
representation passes, not a memo inside them.

## 1. The cost, measured

On windows the compile of twosum takes 1.95 s against the old compiler's 0.61 s, and five other programs are 2–3× slower
(`-timing`, 2026-12-06). Half of each compile is the decision taken again after each representation pass and each round of ι
(`afterRung`). Counted on twosum: 184 decisions over 36,989 values, the program's own function decided 10 times at up to 5,223
values; the old compiler at ae4f4d5 took 26 decisions over about 9,300 values, its program 208 values at most, decided 3 times,
because it decided a program's definitions as functions (ADR 0113), `by-map`, `by-search`, `print-int` each apart.

The evaluator stages each call of a definition inline, marked as a block (`eval`'s `block`, `ir.BlockMark`), so that the decision,
the claims and the representations read each call under its own facts; it makes the blocks functions only after IR_P
(`ir.Outline`, step 3, shapes-2026-12-02), and only on LLVM. Every pass between legality and IR_P therefore runs, and decides
again, over the whole inlined program. Two attempts to make those decisions cheaper without changing what is decided failed
(slowcompiles §2–3): the analysis reads a statement's context, so nothing short of tabulating it with its context is exact.

## 2. The algebra

**A program is a context applied to blocks.** Write the inlined entry as C[b₁, …, bₙ], each bᵢ a definition's body at a call,
with its free values the call's arguments. Two blocks are *one shape* when they are α-equivalent: one text up to the renaming of
their free values and their own values. Anti-unification (Plotkin 1970, Reynolds 1970) is the least general generalization of a
set of blocks: the shape with a parameter where their constants differ, today's `group`.

**Legality is decided before ρ chooses** (ADR 0210), on C[b₁, …, bₙ] whole: every operation proven in its word under its own
instance's facts, the claims decided, termination decided. Nothing after it decides a verdict of the program: it chooses how each
value is held (the words, the pairs, the double word, the rung) and how each operation is computed (ι), each choice a function of
the statement and the facts of what it reads.

**Each later pass is sound under any facts that contain the true ones.** Write a pass as P_F, its choices read off facts F. If
F ⊑ F′ (each fact of F′ contains F's), then P_F′ computes the same values as P_F: a wider fact chooses a representation that holds
every value the narrower one held, and a realization proven under the wider fact is proven under the narrower (ρ is chosen
from proven sets, ADR 0079; ι per instance where the facts prove its domain, ADR 0088; both monotone in the facts, since a proof
under F′ is a proof under F ⊑ F′). This is what the passes already rely on when the decision widens at a loop's head.

**The factoring theorem.** Let the blocks of one shape g be bᵢ for i ∈ I, with facts Fᵢ, and H = ⊔ᵢ Fᵢ their hull at g's values.
Then outlining g, running the passes on g under H, and calling it at each i computes what C[b₁, …, bₙ] computes after the passes
(by the soundness above, each P_H(g) at i computes P_Fᵢ(bᵢ)'s values), and

    P(C[g(x₁), …, g(xₙ)]) = P(C)[P_H(g)(x₁), …, P_H(g)(xₙ)],

each pass run once on g and once on the context, whose calls of g are opaque with g's results' facts the hull of the instances'.
What it may lose is precision: where H chooses wider than some Fᵢ (a value held in U, or computed in the double word, where one
instance alone needed the word), that instance's code is the wider one. It never loses a verdict, since none is decided after
legality, but one: a pass that refuses a term it cannot prove (ι's realization under its `where`, the double word's theory
"not proven where it is inlined"). There P4's net applies, as ADR 0113's kept functions did: the shape whose pass refuses under
H is not outlined, its instances inlined, and the entry passes again; factoring never changes a verdict (ADR 0102).

**Bounding the loss: one shape, one class.** The representation passes choose by the class of a value's fact: the signed word S,
the unsigned word U, the double word E, ℤ (ρ, ADR 0151's rows); two facts in one class choose alike. So blocks are one shape only
where every value's class agrees across them, as today's post-IR_P grouping already reads a range by its rung (`repOf`). Within a
class the hull chooses as each instance would for ρ; ι's per-instance narrowing (a shift's bare instruction where its count is
proven below the width) may still read the hull wider, and its cost is measured, not assumed.

## 3. The design

1. **Legality on the inlined entry, unchanged**: claims, the decision, termination, as today (`ir.Complete` to `DecideExpanded`).
2. **The factoring**, on LLVM where functions are printed: the blocks grouped by shape and by every value's class (anti-unification
   over IR_A, the hull of the instances' facts at each of the shape's values); each group of two or more instances, or one above the
   size threshold, outlined as a function whose parameters' facts are the hull, and whose results' facts are the hull of the
   instances'.
3. **The passes per function**: the rung, the words, the pairs, the double word, the maps, `mod`, the storage and ι, each function
   decided again only within itself; the context's calls opaque, their results' facts given.
4. **P4's net**: a function whose passes refuse is dissolved, its instances inlined, and the entry passes from step 3 again.
5. **IR_P per function**, then today's outlining for what remains inlined (the blocks below the threshold, the dissolved ones).

## 4. What changes, and how it is judged

- **Compile time**: the decision after each pass is of the context and of each shape once, the old compiler's order of size
  (twosum's 26 decisions, 9,300 values). Measured by `-timing` and the six programs serially.
- **Emission**: on windows, wherever a shape's hull chooses wider than an instance did. It is kept by ADR 0207's gate (the
  answers, the proofs, the time), with the run time of the gauntlet's windows programs and the differential measured, no slower,
  and accepted with its reason; a difference that is slower is a shape split by class too coarsely, and is fixed.
- **Verdicts**: unchanged, by construction (legality first; P4's net), and by the check (every refusal's text).
- **The hosts' printers** (Go, the JVM, JavaScript) splice every block back today and pay no such cost; they are unchanged.

## 5. Witnesses, with the build

- **The hull, not one instance's facts**: `PlantShapeOneInstance` runs a shape's passes under its first instance's facts; a program
  whose two calls of one definition differ in class past the word (one instance in S, one past it) then computes the other wrongly,
  which the differential's run against its oracle sees.
- **P4's net**: `PlantShapeNetOff` keeps a shape whose pass refuses under the hull; a program accepted inlined is then refused, and
  the check's refusal texts see it.
- **The factoring theorem on the corpus**: every program on windows run, its answer the same with the factoring and without it
  (the differential, and the gauntlet's windows harness).

## 6. What is not decided here

Nothing waits for hamza: the change follows from ADR 0210 (legality before ρ), ADR 0102 (factoring keeps every verdict) and ADR 0113's
kept functions, which this restores in the evaluator's terms. An ADR records it with the build: "legality per instance,
representation per shape", amending step 3's "facts per instance, code per shape" (shapes-2026-12-02) where the representation
passes are concerned.
