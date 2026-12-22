# 0262 — A failure that is held is used: a `var` is the names of its versions

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "About the failure, yes build it"). Built ([heldfailure](../../gauntlet/results/heldfailure-2026-12-22.md)). Extends [0043](0043-relevance-is-checked-where-a-binder-meets-its-value.md) to what [0047](0047-state-is-a-binder-and-the-threading-is-the-compilers.md)'s state holds, and builds its item 3 for products. The derivation is [held-failures-research](../held-failures-research.md).

## Context

A value of a `relevant` variant is used on every path of its binder's scope (ADR 0043). That was asked of names. Put in a `var`, a pair not taken apart, a record or a table, a failure was dropped in silence. An error overwritten and an error gone out of scope are two of the three kinds of loss found in Linux's file systems (Rubio-González et al., PLDI 2009).

## Decision

1. **A `var` is the names of its versions.** A store makes a version, whose scope ends at the next store or where the block does. So the rule is ADR 0043's, of each: what a store wrote is read on every path from there before the version ends.
2. **One judgement for a name and a `var`**, U(e, k): whether what is held before e is read on every path through e and what follows, k that question at e's end. A store ends the version, U(r := e, k) = U(e, ⊥); a choice is ∧; a loop is the greatest L with L = U(its body, k) where `again` is L. A name is a `var` nothing writes.
3. **A product owes what its components owe.** A record is asked by its fields, each a name of its own; a tuple and a table are asked whole, and reading any of one is its use.
4. **An override reads every field but its own**: `p with { l : e }`, and `p.l := e`, do not read `p.l`.
5. **A place lent to a definition is its caller's**, followed into the definition's body; a function that writes a `var` is asked where it is applied.

## Consequences

- No program of the corpus is refused by it, and its emission is byte-identical.
- A first value put in a `var` to be written over, `var r := result.'ok(0)`, is refused. The `var` begins with the first call's result.
- A table rule that is never read owes nothing: none of its elements was made.
- It is the walk a lock needs (lock-research §4): a lock given up on every path is a value used on every path.

## Why not

- **A second analysis for cells**: two judgements that must agree on every form of tree. With one, 𝒰 (`core/usage.go`), the specification for names, checks it for cells' reads too.
- **A table by its elements**: that each was looked at is a ∀ over its indices, a claim and no count of uses.
- **An exemption for a success written out**: a second rule for a value errors.md §7.1 treats as any other.
- **A warning**; **refusing a relevant value in a `var`**; **asking where the program ends**: held-failures-research, its "Why not".
