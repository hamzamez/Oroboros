# 0220. A target file is the language's static level, run as phase 0

Date: 2026-12-11
Status: Accepted (hamza, 2026-12-10: "I agree", on [targetlang-research](../targetlang-research.md) §7)

## Context

target-system.md §6.3 (2026-09) gave a target library "all of the language" for its definitions and kept one restriction: **a
target library may not declare**, since P_T, the target's primitives, was the β/δ reducer's parameter, and a declaration
computed by reduction would have made the parameter depend on its own use. A target file's declarations are therefore a fixed
list of shapes read into the old notation (core/jreadtarget.go, 1,809 lines) and matched by a loader of 10,042 lines with 163
refusals, each shape added when a host needed it: three set formers by name at a target's root, a generic declaration as a
special case, a set alias as a declared name.

The reducer was deleted at step 5 (reducerdel-2026-12-06), and staging is evaluation (ADR 0203). The question in front of
hamza (2026-12-10: "the root cause is the restriction of what can be written in a target file, we should determine what part
of the language runs in a target file") came from a program: crypto/pbkdf2's and crypto/hkdf's functions are generic over a
hash, Go's `func() H`, a set former a module could not declare.

## Decision

1. **A target file is a program of the language's static level, closed over the target, whose value is the target's model**
   (ADR 0021: a target is a model of Σ_L extended by Σ_H). Its carriers, operations, laws and choices (`repr`, `realize`) are
   static values; loading a target is staging that program.
2. **The stratification is the phase distinction** (Harper, Mitchell and Moggi 1990; Flatt 2002): phase 0 is the target's
   static program, evaluated once a target (and once a machine, by the instance store); phase 1 is each program's staging
   against its value. P_T depends on phase 0's evaluation and never on a program's. "A target may not declare" was this
   restriction's form under a reducer that could not run phase 0, and it is replaced by it.
3. **What stays restricted is derived, not listed**:
   - closed over the target: a target's static program names Σ_L, its host's primitives and the layers it glues, never a
     program (target-system.md §6.3's free-name condition, now on declarations too);
   - static in a declaration: a set, a header, a template's text, a law are static values, and a declaration whose value would
     need a run-time value is refused where it is written, by the evaluator's rule for what reaches run time (ADR 0213's form);
   - terminating: phase 0 is staging, its loops bounded by staging's fuel (ADR 0217), a target that does not load refused with
     the round it stopped at;
   - deterministic and pure: no host call runs at phase 0; a host operation is declared, not called; the instance store's key,
     the target's digest, stays a function of the files.
4. **A set former is a static function from sets to sets** (a type operator, kind `* → *`): `pub fn Constructor(H ⊆ Any) {
   host set "func() ${H}" }` at any name in any module; `Array`, `Map` and `cell` the same rule at the language's own formers,
   a target's `realize Array(A) = host set "[]${A}"`. Two applications are one set where their values are equal.
5. **Built in the order of targetlang-research §6**, each step gated as ADR 0207 (emission byte-identical, each refusal's text
   kept or improved): a former in a module by the static level first, the program that asked; then every `set` form as phase
   0's value; then declarations; then the model's record, and with it the old notation's datums and jreadtarget's translation.
   The loader's 163 refusals are censused first, each to reappear as a rule of the static program or a check of the model, or
   be shown dead.

## Why not

- **Keep "a target may not declare" and add shapes as hosts need them**: the three formers by name, the generic declaration,
  the alias are such shapes, each a case where the algebra has one rule; the next host's need is a fourth. A list of cases is
  not the derivation (CLAUDE.md's first working rule).
- **Let a target's declarations be computed by a program's staging (phase 1)**: then P_T would depend on each program, the
  dependency §6.3 refused for a good reason; the instance store, keyed on the target, would key on programs.
- **A separate declaration language for targets** (a schema): two languages for one model, whose static level already is
  the language's.

## Consequences

- target-system.md §6.3 and theories.md §5 are amended: a target library declares, at phase 0.
- pbkdf2's `Key` and hkdf's functions generic over `Constructor(H)`: step 1 built 2026-12-11 ([former](../../gauntlet/results/former-2026-12-11.md)),
  as a case of the loader whose meaning is item 4's; steps 2–4 make it phase 0's.
- Built 2026-12-24: a host declaration is one node from the reader to the loader ([hostdecl](../../gauntlet/results/hostdecl-2026-12-24.md)), and so is every other form ([targettrees](../../gauntlet/results/targettrees-2026-12-24.md)); the old notation is read in no target file. A name written in one is resolved by one function ([names](../../gauntlet/results/names-2026-12-25.md)), 2026-12-25; nothing is left.
- settypes step 2 ("until a program states a set it cannot write") has its target half here: `func() H` is such a set.
- How the static program is read (D and `syn` today, or the trees: set-aside-2026-12-10 §2) does not change this decision;
  it changes which front end step 1 is built on.
