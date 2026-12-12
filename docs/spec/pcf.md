# What the core actually is: PCF with a parameterised constant set

**Record**: how the core was identified, 2026-08; what it is now is [abstract.md](abstract.md)'s §2. Its text and its notation are what they were when it was written.

This supersedes [core-0 §0](core-0.md), which claimed three departures from λ-calculus. **All
three are wrong.** Recording the correction, and the algebra questions it answers.

> **⚠ The title is now historical — see §9.** [ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)
> rejects recursive definitions, which removes `fix`, which is the one thing that made this PCF
> rather than plain applied λ-calculus. §1–§8 are the record of how the identification was reached
> and are still worth reading; §9 says where it leaves us and what is kept from the literature.

---

## 1. The three departures, refuted

| Claimed departure | Verdict |
|---|---|
| **Literals** are primitive terms, because Church numerals would allocate | **Wrong.** λ-calculus *with constants* is standard — applied λ-calculus, Church's own. Reducing `(add 2 3) → 5` is precisely what Barendregt calls δ-reduction. The name was already borrowed while the thing it names was called a departure. |
| **Multi-argument λ**, because currying builds intermediate closures | **Wrong.** Currying is an isomorphism, `(A×B→C) ≅ (A→B→C)`. A representation choice with no semantic content. |
| **δ on definitions** instead of the **Y** combinator | **Wrong, and the correction is the useful one.** See below. |

### The third one properly

`(def f t)` where `t` mentions `f` is a recursive equation whose meaning is the **least fixed
point**. That is `fix`, taken as primitive rather than encoded.

**λ-calculus + constants + `fix` = PCF** (Plotkin, 1977). One of the most studied calculi there
is.

And the stated *reason* was wrong too. "Y allocates" is a performance claim. The real obstacle is
mathematical and sharper: **`Y f` has no normal form.** A calculus whose semantics is *reduce to
normal form* cannot express general recursion by encoding it — so `fix` must be primitive, and
must not be unfolded.

Which is exactly what `markRecursive` does, and that has a name too: the **unfolding strategy**
problem in partial evaluation. "Do not unfold recursive calls" is the standard answer
(Jones, Gomard & Sestoft).

## 2. So what is it

> **PCF, reduced to normal form at compile time, with the constant set as a per-target
> parameter.**

Every word has a literature behind it. **Nothing in the mathematics is new.**

What is new is architectural: making Σ a *per-target* parameter, and treating the resulting
normal form as the compilation output. A name that is a constant on one target and a defined
function on another is not a different calculus — it is the same calculus instantiated twice.

That is a smaller claim than "a new core" and a truer one, and it is the one worth defending.
It also means the whole body of PCF results — confluence, standardisation, adequacy — applies
directly rather than having to be redone.

## 3. Reduction order: the let discipline is call-by-need

| Strategy | Argument reduced | Result shared |
|---|---|---|
| Normal order — what `core/reduce.go` does today | once **per copy** | no |
| Applicative order | once | no |
| **Call-by-need** | **once** | **yes** |

[concerns.md §1.1](concerns.md) describes a "let-binding discipline". That description named a
mechanism without naming the thing: **it is call-by-need**, and the `let` node is Wadsworth's
sharing node made syntactic.

### The generalisation

Sharing a **closed value** gives a `let`. Sharing a **term with free variables** gives an
extracted function, called from each site. Same operation, two granularities:

```
shared closed value       →  let
shared term with holes    →  outline a function
```

Which one wins is already measured — [the size baseline](../../gauntlet/results/size-2026-08-13.md)
says *outline above the host's inlining budget, specialize below it*.

### Where the boundary goes

- **Call-by-need is core.** It is a reduction strategy; it changes the normal form.
- **Outlining is residual-layer.** It is a size/speed tradeoff on already-normal terms, with a
  measured answer.

Different machines, different times, and the split matches [q5](q5-do-we-need-rules.md)'s
source→residual versus residual→residual line.

## 4. The algebra of `def`

### Can a `def` contain `def`s?

```lisp
(def f
  (def n 1)
  (def m 1)
  (add n m))
```

Does not parse today; `def` takes one term. It is a **local `letrec`**, and it is **derivable**:
lambda-lift the inner definitions to top level with fresh names, passing any captured variables
as extra parameters.

**Decision: sugar, not core.** Flat top-level `def` remains the core. Nesting is a surface
convenience whose desugaring is lambda lifting, and whose cost is exactly closure conversion —
already priced in [g6](../derivations/g6-escaping-closures.md).

### Can a `def` call itself?

```lisp
(def f (f))
```

**Mathematically** this is `f = f`, whose least fixed point is **⊥** — divergence. A
well-defined denotation, not an error.

**Operationally** `markRecursive` marks `f`, δ never fires, and `(f)` survives into the residual.

~~and the emitter produces a target function that calls itself~~ — **it does not.** Written as a
prediction and never run; when it was finally run (2026-08-15) it printed
`no Go form for primitive "countdown"`. **No backend emits a recursive definition at all.**
`Residual` was fixed to accept *primitive **or** recursive definition*, which was the right fix,
and it made the residual look emittable when nothing downstream could emit it. Settled by
[ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md): recursion is **rejected**, so
the question `f = f` asks is now a question about the mathematics only.

So the paragraph above is right about the *mathematics* and was wrong about the *compiler*, which
is the fourth instance of the pattern §8 is about — this time not an inflated name but an
unrun claim. The lesson generalises: **a sentence in a spec describing what the code does is a
test that has not been run.**

## 5. Do we need a macro system?

**No, and the reason is structural.**

Lisp needs macros because evaluation happens at runtime, so a second mechanism is required to
compute at compile time. Here **everything** is compile time — so a macro and a function are the
same object, and **δ+β *is* macro expansion.**

The Lisp insight, inverted: Lisp has macros because it has a runtime; a fully staged language does
not need them.

The rewrite rules of [q5](q5-do-we-need-rules.md) are therefore *not* a macro system. Macros
expand source **before** evaluation; those rules act on the residual **after** reduction. They are
peephole optimisation, they sit above the core, and they cover only residual→residual — exactly
where q5 put them.

## 6. What this changes in the documents

| Document | Change |
|---|---|
| [core-0 §0](core-0.md) | **Wrong.** The three-departures table is replaced by the PCF identification. |
| [the-atom.md](../the-atom.md) | Framing survives — "normal form as a parameter" is still the contribution — but "three constructs and one parameter, as small as λ-calculus" should say **PCF with Σ as a parameter**. The novelty is architectural, not mathematical. |
| [concerns.md §1.1](concerns.md) | Rename the concern: it is call-by-need, not a bespoke discipline. Add the outlining generalisation. |
| [q5](q5-do-we-need-rules.md) | Unaffected. The δ / rules split holds, and §5 now also answers "is this a macro system" — no. |
| `core/reduce.go` | `Residual` must accept recursive definitions as legitimate survivors. **Done** — and it exposed §4's real problem: nothing *emits* them. `RecursiveNames` now reports that at the point of emission. |
| [def.md §9, §10](def.md) | New: recursion reduces but does not compile, and therefore tail-call optimisation is not guaranteed and not currently live. |

## 7. What was right, and worth keeping

Worth separating from the corrections, because the record should show both:

- **The parameterised normal form.** Still the contribution, still executable, still one word of
  target declaration between a BLAS call and a loop.
- **Fusion by δ+β with no fusion rules.** Predicted on paper in q5, confirmed by running code.
- **The recursion side condition**, derived from termination and confirmed to be the standard
  partial-evaluation answer.
- **Every measurement.** None of this touches the gauntlet.

## 8. What was wrong, and why it kept happening

Three framings have now been corrected: "a vocabulary" → the atom; "three departures from λ" →
PCF; "a bespoke let discipline" → call-by-need.

The pattern is the same each time: **an existing, well-named thing was described as if it were
new.** That is worth watching for directly, because it inflates the apparent novelty of the
project and — worse — it forfeits the literature. Calling `fix` a departure meant not reaching
for PCF's results. Calling call-by-need a discipline meant not reaching for Wadsworth.

The corrective is cheap: before describing something as new, name the closest existing thing and
say what the difference is. If the difference is empty, use the existing name.

---

## 9. It is no longer PCF, because `fix` is gone

**2026-08-16.** [ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md) rejects recursive
definitions outright. That removes the pillar this whole document was built on, so the
identification has to be redone rather than annotated.

§1's third correction said: `(def f t)` with `t` mentioning `f` is a recursive equation, its
meaning is the least fixed point, that is `fix`, and **λ + constants + fix is PCF**. Every step is
still true *about the mathematics*. What changed is that the language no longer contains the first
step. A recursive equation is not a term you can write; it is an error.

### So what is it now

> **Applied λ-calculus** — untyped λ with a constant set — plus **δ over a non-recursive definition
> environment**, with the constant set a per-target parameter, reduced to normal form at compile
> time.

That is still entirely standard, and still not new: constants are Church's own applied λ-calculus,
and δ-unfolding of non-recursive definitions is what every partial evaluator and every macro
expander does. Only the *name* changes, and it changes to something smaller. The architectural
contribution — Σ as a per-target parameter, normal form as output — is untouched, which is the
point §2 was making and is the reason this correction costs nothing.

### What we keep and what we lose from the literature

| | |
|---|---|
| **Church–Rosser / confluence** | Keep. It is a theorem about β in untyped λ, independent of constants. δ over a definition environment with no duplicate names is non-overlapping, so the combined system should stay confluent — *should*, because that is an argument and not a proof, and [core-0 §6](core-0.md) still lists confluence as unproved. |
| **The unfolding-strategy result** (Jones, Gomard & Sestoft: do not unfold recursive calls) | Keep as the *reduction* answer, which is what δ still does, and which is why the reducer stays correct on a term the front-end rejects. |
| **PCF's denotational results** — adequacy, full abstraction, the Scott model of `fix` | Lose. They are all about `fix`. Nothing here was using them; the identification was worth having for the vocabulary, not for a theorem we had drawn on. |

### The interesting consequence

Removing recursion did **not** buy termination, and it is worth being exact about why.

```lisp
(def omega (fn (a) (a a)))
(omega omega)
```

```
reduction did not terminate within the step limit
```

Self-application still diverges. Untyped λ-calculus has no normalisation theorem, with or without
`fix`, so the fuel limit is still doing real work rather than guarding an empty case.

But the remaining divergence is now a *narrow and named* one. Simply typed λ-calculus with
constants is **strongly normalising** (Tait, 1967), and `(a a)` is exactly the term simple types
reject. So:

> After ADR 0014, the only source of non-termination in this language is the one a type system
> would remove.

That is a real target and this document is not the place to decide it, because it points the
opposite way from the measurement in [types-direction.md](../types-direction.md): the checker we
have runs on the **residual**, after reduction, which is cheap precisely because reduction has
already made the term monomorphic and first-order. Strong normalisation would need a check on the
**source**, before reduction, which is a different and much larger checker. The trade is
*guaranteed termination* against *a second type system*, and neither side of it has been measured.
Recorded here so it is not rediscovered as a surprise.

### What this changes in the documents

| Document | Change |
|---|---|
| Title and §2 of this file | "PCF" is now a historical identification. The current one is above. |
| [core-0 §0](core-0.md) | Third bullet carries the supersession. |
| [core-0 §6](core-0.md) | "It stays in the residual as a target function" was false and is struck; the termination row now rests on fuel plus the absence of recursive definitions. |
| [the-atom.md](../the-atom.md) | The `fix` in its banner is struck. |
| [def.md §3](def.md) | The `def`/`rec` split is **withdrawn**, not deferred: there is nothing left for `rec` to opt into. |
