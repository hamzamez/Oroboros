# 0235 — `decimal` is the integers' own function, by its path

Date: 2026-12-13
Status: Accepted (hamza, 2026-12-13: "does decimal belong to the language or to the Library? And is overloading a thing we should consider or not?", "what does the algebra say?", then
"agree"). Completes [ADR 0161](0161-a-program-and-its-target-share-only-the-language.md) item 4 and [ADR 0147](0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md) item 6.

## Context

`decimal` writes an integer in base 10. Every program has it with no `use` (ADR 0147), and a module may define one of its own (ADR 0161), as `num` does for a number at k places. In such a module
the first had no name left: `fn decimal(h, l) { decimal(h * 10 + l) }` is refused as recursive. `num/u128` was given a module of one line to get round it, and `num` had written the digit loop a
second time, with a limit at 2⁶³ that ℤ's rendering does not have.

## What it is

1. **It is no generator of the language.** A numeral is defined by `/`, `%` and `++`, so `decimal` is a definitional extension of the language (Shoenfield §4.6), a library's function. That a target
   writes it as its host does, by how the integer is held, is a realization of it (ADR 0088) and says nothing of where it belongs, as `order.compare_strings`' does not.
2. **A symbol is a pair, a theory and a name.** A bare name is an abbreviation that leaves the theory out. `decimal` was the one name with no pair, so to shadow it was to lose it.
3. **Its theory is ℤ's, below `num`'s.** A number at k places is an integer, 250 for 2.50, with a point put in: num's is defined from ℤ's, and a module comes after what it is defined from.

## Decision

1. **`int`, a library module, holds ℤ's functions by their path; `int.decimal` is `decimal`.** The bare name stays open to every module, and a module that defines its own calls `int.decimal`.
2. **`num.decimal` is written over it**, and renders a number of any size, as `num.sexagesimal` does: the whole part ends where the number runs out, the places after k digits. They were one loop with a bound.
3. **The law `num.decimal(n, 0) == int.decimal(n)` is checked on every target** (`gauntlet/differential/cases/int-decimal.oro`), with what the numeral is, the digits by division.
4. **No overloading.**

## Why not

- **Overloading: one name at several sets, chosen by the argument's.** Sets overlap, and an element has no least one: 5 is in 0..9, in Int and in N. Two functions of one name that agree where their sets
  meet glue to one function, which the language writes as one; two that do not give `f(5)` two values, and which is taken would depend on what the compiler knows of 5. A numeral is the second kind:
  5 at two places is `5.00`. What tells variants apart is a tag (ADR 0196), where sets are disjoint by construction, and `case` is the dispatch. A name of one idea at several sorts, `len`, `==`, `+`, is the
  language's and closed (overloading.md §3b).
- **`decimal` in Σ_L**, no module's to define: `num.decimal` would need another name, and it is no generator (item 1 above; ADR 0161 refused it for the first reason).
- **A path for the language itself, `lang.decimal`.** It would name a function by who writes it and not by what it is of.
- **A definition's own name in its body read as the outer one**, as ML's `let` does: `fn decimal(h, l) { decimal(h * 10 + l) }` would then mean what it says, since recursion is not in the language (ADR
  0014). It would answer a program that meant recursion with another function, in silence, where a refusal tells it, and only for a name some outer scope has.

## Consequences

- `lib/num/text.oro`, of 2026-12-13, is gone. A module that shadows any prelude name needs no module made for it.
- `lib/int.oro` defines `decimal` from a child module where the name is still open, with nothing added to the compiler.
