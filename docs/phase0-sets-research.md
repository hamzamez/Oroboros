# Sets at phase 0: what the target's set forms compute, and what step 2 changes

ADR 0220 step 2 ("sets as phase 0's values: every `set` form evaluated so, the loader's set shapes deleted"), derived before it
is built. Its prerequisite, the census of the loader's checks, is done (loadercensus-2026-12-11: of the 56 checks of meaning, 34
witnessed, 13 dead, 4 wrappers, 5 owed).

## 1. What a target's set forms denote

A target's sets are an algebra of terms over the target's atoms, and the model interprets them.
- **The signature Σ_set**: the atoms (each `set S = host "…"`, 239 of them), the target's formers with their arities (each
  `set F(A, …) = host "…"`, since former-2026-12-11 in any module), and the language's own formers (Array, Map, cell, the
  products, records, ranges, F64's grids).
- **The terms T(Σ_set)**: what a header writes, `Array(go/hash.Constructor(go/crypto/sha3.SHA3))`. Their canonical spelling,
  `core.TypeTerm`, is the term itself: a free algebra, two terms one set iff they are one term. That is the evaluator's set
  value `set{ty}` (eval/value.go), and the reason no structure need be added to it.
- **The interpretation in host text**, spell : T(Σ_set) → String, the unique homomorphism fixed by each atom's spelling and each
  former's template: spell(F(A₁, …, Aₙ)) = template_F[spell(A₁), …, spell(Aₙ)]. `Target.ty` computes it, lazily, at each use.
- **The definitions** (`set S = T`, 103 of them): S ↦ ⟦T⟧, a static binding. `unfoldAliases` is δ to a fixpoint, refusing a cycle;
  with no recursion in the static level (ADR 0014, a definition's body naming only earlier names), δ to a fixpoint is evaluation
  of a let-sequence.
- **The claims** (`set Q = fn(x ∈ S, …) (R) markers`): a static value of its own sort, an arrow, which `Callbacks` holds.

So for sets the loader's maps (`Types`, `Formers`, `Aliases` unfolded, `Callbacks`) are exactly the model's interpretation. The
loader already computes phase 0's value. What it does not do is compute it as the language's static level does.

## 2. What step 2 changes, then

Three things, each a deletion.

**One reader.** A target's set forms are read by J's target reader into the old notation's datums (`core/jreadtarget.go`'s
`hostSet`, `claimSet`), then matched by the loader (`parseType`, `aliasOf`, `parseCallback…`). At phase 0 they are J's own
declarations read by the program reader: `set S = T` is already J (spec/j.md §2.3, a set's definition), and `host "…"` its
one primitive, a host atom with a spelling. The old datums for sets, and their matching, are deleted.

**One rule for names.** A set's name is resolved by the loader's own `resolveTypeNames`, `throughUse` and `ResolveTypeIn`
(names.go), beside the program's resolution (ADR 0073, 0218). At phase 0 a target module is a module, resolved by the one rule
the trees have (frontresolve-2026-12-10); the loader's copy is deleted.

**One evaluation.** An alias's δ and a former's application (`Instantiate`'s substitution, `ty`'s fill) are β on static values.
The evaluator applies a static λ to sets already (`go.as(I, T ⊆ I)`, `errors.AsType(E)`, ADR 0063); a former is such a λ whose body
is a host atom, `λĀ. host(template[spell(Ā)])`.

## 2a. A program's set definitions are already eliminated, by the reader (found 2026-12-11)

How the language evaluates a set definition today decides what "one evaluation" means for a target's. It is not the evaluator:
J's reader eliminates a program's set definitions as it reads them (`core/jparse.go`'s `setDefs`, `setFns`), as eliminable
definitions (Padoa): `set S = T` is unfolded where S is named, `set F(x̄) = e` at each application, F(ā) = e[ā/x̄], and a `pub`
one across modules (`importSetFns`). A definition of the static level that is eliminable is evaluated by eliminating it, so the
reader's unfolding is the language's evaluation of a set definition.

A target's are eliminated by another procedure, the loader's δ to a fixed point over the glued target (`unfoldAliases`), and the
two differ in one thing only, their scope: a target's set definitions span its files and its layers, which are glued after each
file is read, as a `pub` one spans modules. So sub-step 1 is **a target's set definitions eliminated by the reader's rule, in the
scope of the glued target**, the loader's δ deleted. The evaluator stages what is not eliminable: a static function applied to
sets with a body that is no set term (`go.as`, a generic declaration), which step 3 reaches.

## 2b. A target's set definitions are eliminated in the colimit, because a target is a theory with a parameter (found the same day)

§2a would eliminate a target's set definitions as each file is read. A survey of the 87 target set definitions refutes it: the four
pointer-width names of basetsd.h (`ULONG_PTR` and its siblings) are defined by each windows member's `model.oro`, 0..2^64-1 on
`windows` and 0..2^32-1 on `windows32`, and used by the shared `win32` headers. The `win32` layer is a theory with a parameter
(ADR 0093, 0122, 0126): its files name a set that only the member glued after it defines. A `win32` header read alone cannot know
what `ULONG_PTR` is.

So a target's definitions are eliminated **in the colimit**, the glued target, where the parameter is instantiated: that is
where the loader's δ runs, and the place is forced. A program is closed, with no parameter, so eliminating per file is
eliminating in its colimit. The two are one δ, applied to two objects, each at the only place it can be. For sets, then, there
are not two evaluations of one meaning: one elimination, written twice in code.

**What that leaves of step 2.** The decision (a) of set-aside-2026-12-11 §1, phase 0 in `eval`, stands where the evaluator
genuinely evaluates: a static value that is not eliminable, a declaration as a static λ, a generic declaration, a former whose
body is not a set term (step 3). For sets, step 2 is:
1. **the names**: a target's set names resolved by the trees' rule (frontresolve) and not by names.go's copy, the one place where
   the target's rule is a second statement of the program's;
2. **the δ shared**: one elimination procedure over canonical set terms, which the loader runs in the colimit and which a
   program's cross-module `pub set S = T` (a set function of arity 0, beside `importSetFns`'s) can run too;
3. the reader's datums for sets go with the model's record, step 4.

## 3. What stays

- **The spelling homomorphism**, `ty`: the printers need a host spelling, and it is computed from the interpretation, wherever
  that interpretation is built.
- **The model's checks of sets** (the census's witnessed ones): a language set redefined (`langTypes`, ADR 0159), an alias for a
  product, a former's parameters names, two layers' spellings glued (`combine`), each moved as a check of the model's value
  with its test.
- **`TypeTerm`'s canonical spelling**, the free algebra's terms.

## 4. The order, and its gate

Each sub-step byte-identical (ADR 0207's gate), each with its result:
1. ~~The alias eliminated by the reader's rule~~ (§2a, refuted by §2b: a target is a theory with a parameter). **The names**: a
   target's set names resolved by the trees' rule, names.go's copy deleted.
2. **The host atom and the former as static values.** `host "…"` a primitive from a spelling to a set; a former a static λ. The
   loader's `parseType` and the reader's `hostSet` deleted.
3. **The claim's arrow** as a static value, `claimSet` and its datum deleted.
4. **Resolution**: the target's set names resolved by the trees' rule, names.go's copy deleted.

What this note does not decide: whether the model's record is a record of the language (step 4 of ADR 0220), and declarations
(step 3). Both follow the same pattern; each gets its note when its step begins.

## 5. Cost and risk

- **Cost**: core/jreadtarget.go's set forms (~200 of its 1,814 lines), emit's `parseType`, alias.go (352 lines) and names.go's
  set resolution go. The evaluator gains a static `host` primitive and the reading of a target's set declarations.
- **Risk**: a target is loaded before any program, once a process (and once a machine, the instance store). Phase 0 staging a
  target's sets must not move that cost per compile. The target memo stays keyed on the target's files, so the staging runs
  once, as the loader does now. Measured at sub-step 1, by `-timing`.
- **The gate**: every program's emission byte-identical, every refusal's text kept or improved, and the census's tests passing,
  each check still met.
