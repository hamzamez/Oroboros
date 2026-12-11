# 0221. A library fragment is a module of the target's colimit, and it calls the target's API

Date: 2026-12-11
Status: Accepted (hamza, 2026-12-11: "I agree with A, and add more, in a library it is preferable to call the target API
already declared instead of using the host keyword")

## Context

A library fragment, `provides T M { … }`, ships module M for target T from a library's directory (ADR 0184: read only in M's
package). A target's own `module M { … }` is the other way a module is written. The two were read by different dispatchers: a
target's module by the module table (`declareModuleForm`), which takes sets, formers, set definitions, named claims, specs,
axioms, `repr … niche`, `include`, host declarations and program definitions; a fragment by the loader's third dispatcher
(`declare`), which takes host declarations, program definitions and `use`, and refused anything else ("expected a host
declaration"). A fragment declaring `pub set Handle = host "*os.File"` was refused, where the same lines in `targets/go/os.oro`
load.

And a fragment may realize its module either by calling the target's declarations or by writing a `host` template of its own.
24 templates remain, all in fragments for the JVM, Node and the browser (`lib/os/java.oro`, `lib/os/node.oro`, `lib/io/*`,
`lib/order/js.oro` and `java.oro`); Go's and windows' fragments call their targets' declarations already (golibos-2026-11-28;
the assessment of that day's T1–T5).

## Decision

1. **A fragment's forms are a module's.** A fragment is read as forms (core.TargetForm, ADR 0220 step 4) and goes through the
   module table: what a module may declare, a fragment may. The limits that stay are derived, not listed: the model's own words
   (`backend`, `repr … word`, `realize`, `triple`) belong to a target's root, which no module is; ADR 0184's package discipline;
   ADR 0218's refusal of a bare name two scopes give.
2. **A fragment calls its target's declared API.** Where the target declares the operation a fragment needs (checked against the
   host, ADR 0022), the fragment calls that declaration, never re-spelling it as a `host` template; where the target does not yet
   declare it, the declaration is added to the target, checked, and then called. A `host` template in a fragment is the
   exception, kept only where no declaration of the target's can say it (a template that is a term over several host calls
   with no single declaration, each such kept one named in its fragment with its reason).

## Why not

- **(b) One dispatcher, with a fragment limited to functions and `use`**: a list of cases. Nothing in the algebra derives
  "a fragment may declare functions but not sets"; it is where the fragment loader stopped. A target is a colimit of layers
  (target-system.md, ADR 0122), and `provides T M` glues module M into it; a gluing is indifferent to which piece declared what,
  the homomorphism load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂) the loader folds by.
- **(c) Two dispatchers as today**: two readings of one kind of thing, a module, and the last loader path reading whole files
  as datums.
- **A fragment's own `host` templates**: each re-spells, unchecked, an operation the target should declare and check once; the
  fragment then holds the host's text in two places, and a host change is found in one of them.

## Consequences

- A library may ship a host type with its operations for a target, without editing `targets/`.
- The fragment loop in `loadProvides` (its own `noteMembers`, `pub` and dispatch) is deleted; a deferred declaration stays a datum.
- The 24 templates are a plan item: each API declared in its target, checked, and called from its fragment (the JVM's
  `Files`, `FileChannel`, the exceptions' kinds; Node's `fs`, `process`; the browser's `TextDecoder`).
