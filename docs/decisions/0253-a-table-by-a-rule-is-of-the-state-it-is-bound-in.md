# 0253 — A table by a rule is of the state it is bound in

Date: 2026-12-19
Status: Accepted (the specification's, tables.md §9, "a table never changes", and [0047](0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md)'s "a name
bound with `=` is a value, which never changes", read at a rule that mentions a place; [rulevalue](../../gauntlet/results/rulevalue-2026-12-19.md))

## Context

`var x := 1; t = array { x + k : k ∈ 0..3 }; x := 50; t[0]` was 50. The same table given by its values, `array { x, x + 1, x + 2, x + 3 }`,
was 1, and a table made of t by a definition had either answer, as the compiler remembered its graph or staged it again. Since 2026-12-01: [0205](0205-a-place-is-a-static-value.md)
made a place a static value, which a λ may capture and which "means what it holds when the λ runs"; a rule is given as a λ, and it ran at
each read.

## Decision

1. **`array { e : k ∈ 0..n-1 }` denotes the graph {(k, ⟦e⟧(k))} in the state where it is evaluated.** It is a table, a value, and its two
   spellings, the rule and the graph, are one.
2. **The graph is still not made**: the rule is staged at each read (tables.md §4), among its places as they were where it was bound. Where
   nothing it reads was written in between, nothing changes.
3. **What a buffer held before a store is nowhere but in a copy**, so a rule over one, read after a later store, is refused by 0205's P3, which
   says to copy it with `alloc`. A segment `b[lo:hi]` was already so. A place kept in memory for its host is refused alike.
4. **A function is no table**: `fn(k) { x + k }` means what x holds when it runs, as before.

## Why not

- **A rule as a λ, read in the state of its read** (what it did): η (tables.md §4) is then false, `array { t[k] : k }` and t differing after a
  write; a name bound with `=` changes; and no reading of a rule may be remembered.
- **Refuse a rule that mentions a place which is written later**: the value is known for a cell, and the program says what it means.
- **Make the graph where it is bound**: an allocation and n evaluations for a table read at one place, which chapter 14 promises is not made.

## Consequences

A rule is an immutable value, so an element of it, staged once, may be remembered without asking what its environment holds: a table made of
tables d deep costs each element once (`ruleElement`).
