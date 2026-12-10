# What part of the language runs in a target file, 2026-12-10

hamza, 2026-12-10, stopping a patch (a loader case for one more set former): "the root cause is the restriction of what can be
written in a target file, we should determine what part of the language runs in a target file".

## 1. What happened

crypto/pbkdf2's and crypto/hkdf's functions are generic in Go, `func Key[H hash.Hash](h func() H, …)`. A definition over sets
is a λ returning a λ (ADR 0066), so the declaration is

```oro
pub fn Key(H ⊆ `go/hash`.Hash) {
    fn(h ∈ Constructor(H), password ∈ bytestring, …) (…) pure { host expr "pbkdf2.Key[${H}](${h}, …)" }
}
```

and it needs `Constructor(H)`, Go's `func() H`: **a set built from a set**, a function from sets to sets. The target file
cannot write one. I had declared the instance at H = hash.Hash instead, which shuts out a constructor typed to a concrete hash
(sha3.New256 answers *sha3.SHA3), and was about to add a loader case for a former in a module. That patch is what this note
replaces.

## 2. What a target file can write today

A target file is read by its own reader (core/jreadtarget.go, 1,809 lines) into the old notation's data (`sig`, `type`,
`const`, `implements`), which the loader matches shape by shape (emit/target.go, 6,216 lines; 10,042 with its companions;
163 refusals in target.go alone). The census of the 142 target files:

| form | count | what the loader accepts |
|---|---|---|
| a host operation, `fn f(…) (…) { host expr/stmt/call "…" }` | 2,724 | a header of sets, a template, `where`, `ensure`, modes, markers |
| a program definition (D_T), `fn f(…) { e }` | ~130 (2,857 `fn` less the host ones) | **the whole language** (target-system.md §6.3) |
| a host set, `set S = host "…"` | 239 | a name and a spelling |
| an alias or a claim, `set S = T`, `set Q = fn(…) (…)` | 103 | what `core.TypeName` can read: the language's formers only |
| a former, `set F(A) = host "…${A}…"` | 6 | **three names only, `Array`, `Map`, `cell`, at the root**; refused in a module |
| a constant, `c ∈ set { v } = host "…"` | 163 | a point and a spelling |
| `repr`, `realize`, `axiom`, `spec`, model words | 107, 62, 58, 9, … | each its shape |
| a declaration with static parameters | 2 | `go.as(I, T ⊆ I)`, `errors.AsType(E ⊆ error)` |

So a target file is two languages:
- **its definitions** are the language, whole;
- **its declarations** are a fixed list of shapes, each one more case in the loader.

Every new thing a target needed has been one more case: a named set in a claim (namedset-2026-12-09), a `where` sorted
(declclaims-2026-12-09), a named slice (namedtable-2026-12-10), and now a former in a module.

## 3. Why: a stratification whose premise is gone

target-system.md §6.3 (2026-09) decided the first half, "how much of the language: all of it, and the constraint is
elsewhere", and kept one restriction as the second:

> **A target library may not DECLARE.** … otherwise `P_T` would depend on reduction, and `P_T` is reduction's parameter. That
> is the one genuine restriction and it is a stratification, not a taste.

The premise was the β/δ reducer. P_T, the target's primitives, was the reducer's parameter: which names halt reduction. A
declaration computed by reduction would have made the parameter depend on its own use.

That reducer was deleted at step 5 (reducerdel-2026-12-06). Staging is evaluation (ADR 0203). Sets are static values
(ADR 0063), and a definition over sets is a λ returning a λ (ADR 0066), computed by staging and erased. What remains true is
the stratification itself. What is no longer true is that it requires declarations to be inert data.

## 4. The algebra: a target file is a static program whose value is a model

A target is a model of the language's signature extended by the host's (ADR 0021, theories.md §5.1). Its parts:
- **carriers:** sets, spelled by the host;
- **operations:** each a template, or a term over host operations (ADR 0089);
- **laws:** axioms, `ensure`s, a `where`'s claims;
- **choices:** `repr` and `realize`.

All of these are **static**: none depends on a program's run-time values. In the language's two levels (closures-direction.md):
- the static level is unrestricted and higher-order, erased by staging;
- the dynamic level is first-order tables and loops.

The model is a static value. So:

> **A target file is a program of the language's static level, closed over the target, whose value is the model.** Its
> declarations are static terms; loading the target is staging that program; P_T is that value.

**The stratification, restated.** It is the phase distinction of module languages (Harper, Mitchell and Moggi, "Higher-order
modules and the phase distinction", POPL 1990: a module's static part is computed apart from, and before, its dynamic part)
and Racket's phases (Flatt, "Composable and compilable macros: you want it when?", ICFP 2002: compile-time code runs at its
own phase, before what it produces). Phase 0 is the target's static program, evaluated once a target (and once a machine, by
the instance store). Phase 1 is each program's staging, against that value. P_T depends on phase 0's evaluation and never on
a program's, which is the content of §6.3's restriction, kept. "May not declare" was its form under a reducer that could not
run phase 0.

**Formers fall out.** A set former is a static function from sets to sets (System Fω's type operators, a kind `* → *`):

```oro
pub fn Constructor(H ⊆ Any) { host set "func() ${H}" }    // Go's func() H; Factory = Constructor(Hash)
```

`Array`, `Map` and `cell` become the same rule at the language's own formers, a target's `realize Array(A) = host set
"[]${A}"`, and no longer three special cases. A former's application is staged like any static application, its value a set.
Two applications are one set where their values are equal, so `Factory` and `Constructor(Hash)` are one set by computation,
not by a declared alias.

**What stays restricted**, each derived rather than listed:
- **Closed over the target.** A target's static program names Σ_L, the host's primitives and the layers it glues, never a
  program. This is target-system.md §6.3's free-name condition, now on declarations too.
- **Static in a declaration.** A set, a header, a template's text, a law: each a static value. A declaration whose value would
  need a run-time value is refused where it is written, by the evaluator's own rule for what reaches run time (ADR 0213's
  form for ranges).
- **Terminating.** Phase 0's evaluation is staging, its loops bounded by staging's fuel (ADR 0217); a target that does not
  load is refused with the round it stopped at.
- **Deterministic and pure.** No host call runs at phase 0: a host operation is declared, not called. The instance store's
  key, the target's digest, stays a function of the files.

## 5. What each form becomes

| today | as a static program |
|---|---|
| `set S = host "…"` | a static constant, the host set spelled "…" |
| `set S = T` | a static binding, S = T, its value T's |
| `set F(A) = host "…${A}…"` (three names, at the root) | a static function from sets, at any name and any module |
| `set Q = fn(…) (…)` | a static value: the claim, an arrow |
| a host operation | a static value: name, header, template; staged, its sets computed |
| a declaration with static parameters (2 today) | the same, a λ over sets returning one, nothing special |
| `c ∈ set { v } = host "…"` | a static binding of a point, its spelling |
| `axiom S ⊆ T`, `ensure`, `where` | laws, static formulas the logic reads (ADR 0049: the logic never prints) |
| `repr`, `realize`, model words | static values of the model's record, each field's meaning as today |
| program definitions (D_T) | unchanged: the language, staged when a program uses them |

The surface hardly moves. The 142 files are mostly already this shape, since J was designed to read them as declarations.
What changes is who reads them: the evaluator, instead of a reader for the old notation and a loader of shapes.

## 6. Cost, risk, and the order it would be built in

**Cost.** It replaces the shape-matching half of a 10,000-line loader and a 1,800-line reader with the evaluator's static
staging and a small primitive set: `host set`, the host operation's value, the model's record. The checks the loader runs
today stay, as checks of the model's value: a declaration's claims sorted (declclaims), its subjects (ADR 0218), its
prototypes (Win32 by header).

**Gate.** It is ADR 0207's again: emission byte-identical, and each refusal's text kept or improved. A target loads to the same
model, so every program compiles to the same text.

**Risk.** The loader's 163 refusals each encode a lesson. Each must reappear as a rule of the static program or a check of the
model, or be shown dead. The census, like 5(e1)'s for the reducer's faults, is the first step.

**Order, each a step with its result:**
1. **A former in a module, by the static level**, the program that asked: `Constructor(H)` as a static function returning a
   host set; pbkdf2's and hkdf's functions generic; `Factory` its instance at Hash. Built in the loader as a static evaluation
   of the target's set terms, the first piece of phase 0, not as a new shape.
2. **Sets as phase 0's values**: every `set` form evaluated so (host sets, aliases, claims, formers, the language's formers'
   realizations), the loader's set shapes deleted.
3. **Declarations as phase 0's values**: a host operation's header and template staged, generic declarations ordinary.
4. **The model's record** (`repr`, `realize`, the model words) as phase 0's value. Then the old notation's datums go, and with
   them jreadtarget's translation.

## 7. For hamza

1. **The derivation's answer.** A target file is the language's static level, closed over the target, run as phase 0. Its
   value is the model, and its definitions are the whole language, as §6.3 already has them. "A target may not declare" is
   replaced by the phase distinction it stood for. Recommended, an ADR (amending target-system.md §6.3 and theories.md §5).
2. **The rewrite, steps 2–4.** It's a rewrite of the loader on the scale of step 5's, gated byte-identical. Recommended in the
   order above, step 1 first, since a program asks for it now.
3. **settypes step 2**, "deliberately not next until a program states a set it cannot write": pbkdf2's `func() H` is such a
   set. Steps 1–2 here are its target half.
