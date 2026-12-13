# 0161 — A program and its target share only the language's signature

Date: 2026-11-23
Status: Accepted (hamza, 2026-11-23: "Go ahead always mathematical and algebraic", on the item
ADR 0160 left owed). Amends ADR 0002's override `▷` by the set it ranges over. Built the same day
([apart](../../gauntlet/results/apart-2026-11-23.md)).

## Context

ADR 0160 left a message owed: a program's `big_of` beside Go's primitive was refused with *target go
returns Int, but its header declares Int*. Reading it found a wrong answer behind it. With no header:

```oro
fn big_of(x) { x + 1 }
export fn main() { io.print_line(decimal(big_of(5))) }     // printed 5
```

δ does not unfold a name the target provides (§3.7's rule), so the call reached Go's inclusion
S ↪ ℤ and the definition was ignored, with only a note. A second door was found by the test: windows
declares no `big-mod`, so the definition was kept as a function, its call an `OCall big-mod`, which
the limb lowering read as ℤ's operator and crashed on. A kept `release` of three arguments would be
read by the storage passes as a region's death.

Measured, the 211 bare names the targets declare outside Σ_L are about 150 starting with `#`, which
no program can write; the representation operators (`big*`, `u64*`, `pair-*`, `int-of-u64`), used by
**no** program; and `decimal`, a function of the language that programs call.

## The law

A definition is a definitional extension, a fresh symbol (Shoenfield 1967 §4.6; ADR 0021). A program
over a target is the **colimit** of two theories over their shared part, Σ_L. A colimit identifies
two symbols only if the shared part does (Burstall and Goguen, *Putting theories together to make
specifications*, 1977): a clash of spelling between the components is renamed apart. So

    P +_{Σ_L} T,   with sym(P) ∩ sym(T) = Σ_L after renaming.

The operators a target writes to realize the language are moreover **hidden** from the program, as
ASL's `hide` removes a symbol from a specification's export signature (Sannella and Wirsing 1983):
ρ chooses them after the meaning is fixed, so a meaning cannot depend on them.

`▷`, the target's own beating a definition, is untouched where the target **offers** a name: a
module member at its path (ADR 0025), or a bare name of a target with no backend, whose names are the
normal form's parameter (ADR 0002). Those are the shared part by the author's intent.

## Decision

1. **R_T, a target's realization**, is the bare names outside Σ_L of a target that prints
   (`Target.Realizes`), and `core.CompilerOps`, what the IR's passes write and read as a call whether
   or not the target declares it. `TestTheCompilersCallsAreListed` holds that set against the IR's
   source.
2. **A root definition named in R_T is the program's**, under a fresh symbol `n#own`, shown and
   exported as written. Only the root needs it: any other module's member is already qualified.
3. **A bare use of a name in R_T that nothing defines is not bound**, in the same words on a target
   that holds the name and on one that does not.
4. **`decimal` is a prelude name.** A program may call it undefined; its own definition shadows it in
   its module, and a library's calls keep the language's. It stays out of Σ_L: no reader writes it,
   and `num.decimal` has always shadowed it this way. Its path, for a module that does, is `int.decimal` (ADR 0235).
5. **`LoadWithDefs` takes the target's theory, not its library alone**, so no caller can load a
   program for a target and forget R_T. `PlantRealizationCaptures` is the fault, and under it
   `big_of(5)` prints 5 again.

6. **A target's term names the target's modules** (added 2026-12-12, [ownlib](../../gauntlet/results/ownlib-2026-12-12.md)). What a realization, a declaration's variant
   or the runtime names is looked for in the library the target was written against before the program's folder. A file `eq.oro` beside a program had been its `==`.

## Why not

- **Refuse a program's definition of a name in R_T.** It is not fresh then, and which spellings are
  legal would depend on the target, or on a reserved union of every target's internals: a program
  would stop compiling when a backend gained an operator.
- **Rename the representation operators into the `#` namespace.** The idiom exists, and it would
  serve item 2 alone, at the cost of every pass, target file and baseline. It does not give item 3,
  and a target's name remains a thing the program's names must be kept from.
- **Keep the override and improve the message.** The message was the symptom. A note does not make a
  wrong answer right.
- **`decimal` in Σ_L.** Σ_L's names are refused as definitions, so `num.decimal`, the library's
  rendering of a number at k places, taught through chapter 9, would have to be renamed, for no
  capture: no construct is written with the name.
- **Unfold the definition without renaming it.** It answers the δ case and not the kept one: the IR
  would still hold a call named like an operator.

## Consequences

- `examples/u128/inz.oro` defines its own `decimal`, no longer overridden. It stays refused on every
  target, and on JavaScript for the true reason, `mulw`'s claim, where the old text said JavaScript
  provides `decimal` with one argument. Its `decimal` on JavaScript is now decided before that
  refusal, so the totals rise by 4 operations and 3 loops, one of them unproven.
- The book's §3.7 teaches the case, and the order is *what the target offers*.
