# Reads where they are written, and a length both arms decide: 2026-11-30

Four defects, three of them wrong answers shipped, found by the first programs of tables past the word
(ADR 0189, the plan's item 8). A wrong answer goes ahead of the plan, so they are a step of their own.

## 1. A read printed after the store that follows it (JavaScript)

```
x = (t[0] mod 100) + (t[1] mod 100);  t[0] := t[1];  t[1] := x
```

printed 112 after 250 turns on the browser and Node, and 75 everywhere else. The inliner's rule
(`ir/plan`, β for `let`) is that a buffer's read moves to its use when no store lies between the two.
It took the use to be **the statement that consumes the read**. That statement is the sum, whose own
value is inlined too, and a sum moves anywhere, its operands with it.

**The rule.** The *site* of a value is where it is printed: the place of the statement that reads it,
or, where that statement's value is itself inlined, that value's site. A read moves iff no effect lies
between it and its site. The definition is by recursion on the use order, so a region is taken
**backward**, each consumer decided before what it consumes, and the result is exact: a read inlined
into a sum that stays put is still inlined.

Two more readers came with it: a pure host call that observes a live buffer (ADR 0069) and an `if`
with a read in an arm had no condition on the move at all.

## 2. A map's length moved past an insert (every target)

`n = len(m)`, two inserts, then `n`, printed 3 for 1. A table's length commutes with a store,
len ∘ set = len ∘ π₁, and the reducer, W7 and the inliner each treated every `len` so. A map's does not:
|m ⊕ {k ↦ v}| = |dom m ∪ {k}|. A map's length is an observer of a live map (ADR 0069), so

- **β** binds it where it was written when what follows inserts (the term cannot say which of the two
  its variable is, so the destination decides, as it does for a read), in a definition it calls too;
- **W7** counts it as a use of the map, so a pass that moves it is refused by name;
- **the inliner** moves it across no effect.

Windows already refused the program (its maps are tables, so W7 saw a read); the JVM, Go and JavaScript
answered.

## 3. An arm of unknown length read as none (every target)

The length of a conditional is its arms' where they agree, and an arm that is an `again` yields nothing,
so the other decides: the empty join. An arm whose length is **unknown** was read the same way. It is
the top of the lattice and not the bottom: `if c { a } else { strings.Fields("x") }` had `len(a)`, and
`t[i]` for any `i < len(a)` compiled, past the end of a table one long. `yieldsNothing` is the bottom,
decided on the term's tails; anything else unknown is unknown.

## 4. A nested loop's buffer had no length (a refusal)

Pascal's triangle in place, a row an inner loop writes, was refused: what an inner loop answers is a
tuple (its unit, its buffer), and only a single result had a length at the outer `again`. By the law of
`threadLengths`, read on the projection π_j of the loop, the component is as long as it was given.

## What failed first

- the first fix of §2 bound the length at β, and the residual `let`'s own rule (ADR 0071) substituted it
  back: the condition is one function, `crosses`, at both;
- the first §2 bound a guard's length under a name, `len(m) < 16 -> { m[k] := 1; … }`, and chapter 15's program lost the
  fact its insert owes: a use evaluated first crosses nothing, so `firstUse` excepts it;
- the first `yieldsNothing` knew `again` alone, and six tests and a differential case said what else holds no value: a
  variant's unselected slot (`#any`), a call into ∅ (ADR 0090), a loop none of whose tails leaves it. The full check
  found them, 15 minutes where the differential and chapter 15 alone are four;
- an insert carries its capacity's mark, `len(m) < cap`, which is logic and never run, and reading it as
  a length bound every insert.

## Faults

`plan.PlantReadAtItsConsumer` (112), `core.PlantMapLengthMoved` (refused by W7) and with it
`ir.PlantMapLengthNoUse` (3 3 3), `emit.PlantUnknownArmEmpty` (accepts), `emit.PlantTupleNoLength`
(refuses). Two differential cases, `read-order` and `map-len-order`, both failing on the commit before.

## Not built

A pure definition that reads a buffer under a loop or a rule, `s = sum(t)`, and then a store into `t`,
is refused: β substitutes it past the store and linearity stops it (the book's finding 173). The same of
`keys(m)`, `t[0:2]` and `alloc` of a rule over `t`. Each is bound where it was written by the rule of §2
once β reads through the λ a loop applies; it is a refusal, so it is in its place in the order.

## Paid and bought

| | |
|---|---|
| bought | three wrong answers, one refusal of a correct program |
| emitted text | none of the 970 runs; 8 new, the two cases on four targets |
| proofs, refusals | none moved: no program of the corpus had any of the four |
| compile time | one backward pass where there was a forward one; `crosses` walks a body for an `insert` only where the argument reads a length |
| language | none: no word, no rule a program meets but the two above, both its own meaning |
