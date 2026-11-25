# 0176 — A rule at a host's argument is its extension; a claim is read modulo its folding

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Agreed to all, go ahead", on the words audit's second pass,
[words-audit.md](../words-audit.md) §6.5 item 5). **Extends [ADR 0115](0115-a-rule-at-an-exports-boundary-is-its-extension.md)**
from an export's result to a host's argument. **Built** ([hostarg](../../gauntlet/results/hostarg-2026-11-25.md)).

## Context

ADR 0115 made a table rule in an export's result its extension, `alloc(rule)`, since "representation
is free in the interior and fixed at the boundary" (g5 §1), and left `alloc` the author's in the
interior, where materializing is a choice whose cost is the point. A host's argument is a boundary
too, and a rule handed to a host was refused (*a table rule that was never allocated*), so programs
wrote `alloc` there. The audit found one more cause of an `alloc` at a host: without it, a literal
handed through a definition to a host lost its elements' set.

## The derivation

1. **The boundary**: a host operation's parameter has the host's representation, as an export's
   result has, so a rule's only meaning there is its extension. ADR 0115's argument, read at the
   other boundary.
2. **The claim modulo folding**: a definition's `where ∀ k ∈ 0..len(t) − 1 : φ`, applied to a
   literal, reaches the recognizer after β and δ as ∀ k ∈ 0..10 : φ[t := (array e₀ … e₁₀)], since
   len of a literal folds. A recognizer of a formula must read it modulo the reducer's equations,
   or what the reducer did changes what is known; and len((array e₀ … e_c)) = c + 1 makes the two
   one formula exactly when the table the body reads is a literal of c + 1 entries.

## Decision

1. `F(…, table(n, f), …)`, F a host operation (a template or a C function), is `F(…,
   alloc(table(n, f)), …)`, through the where-marks around an argument (`emit.MaterializeHostArgs`);
   the language's own operations, where a rule fuses, are not rewritten. A language operation a
   target realizes by a stated term (ADR 0088, 0089: windows' `utf8_text` by `lang.text_v`) is a
   boundary too, since its argument reaches that term's host operations on the IR, after lowering;
   `alloc`, itself so realized, is the materialization and is never rewritten (asciiv-2026-11-25).
2. `ElementsOf` reads ∀ k ∈ 0..c : φ as an element claim on a literal table of c + 1 entries read
   in φ at k.
3. `alloc` stays the author's in the interior, and inside a record's field (a C struct's buffer
   field), which this rewrite does not reach.

## Why not

- **Leave `alloc` to the author at a host**: the program has one meaning there, and the refusal
  asks the author to write what the boundary fixes (ADR 0115's own "Why not", at its boundary).
- **Materialize every rule that reaches lowering**: ADR 0115's: a rule read twice in the interior
  would be allocated with nothing written.
- **Fold less** (keep `len` of a literal unfolded for the recognizer): the reducer's equations are
  what staging is; the recognizer is the one to read through them.

## Consequences

- The book's histogram drops its `alloc`; the literal goes to `forEach` as written, where `alloc`
  had copied it through a typed array.
- `examples/pe/pe.oro`, refused on windows since its rule at a kept boundary (ADR 0113's P8, owed),
  now compiles there: its rule reaches a host's argument; its output and its checksummed copy are
  Go's, byte for byte.
- A rule inside a record's field at a C call is owed: the boundary is the same, the rewrite does not
  walk into the record yet.
