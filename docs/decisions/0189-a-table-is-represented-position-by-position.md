# 0189 — A table, and a map, is represented position by position

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29, on the four questions of [bigtables-research.md](../bigtables-research.md) §7:
"Aren't these all the same thing? And it is about sets and representations?", then "agree"; on a map keyed by strings:
"B, things that depend on it can wait"; on LLVM's element widths: "agree to A"). Amends
[0083](0083-a-representation-is-an-abstraction-function-chosen-by-place.md),
[0147](0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md),
[0150](0150-a-set-is-a-claim-and-rho-alone-chooses.md). **Built**: items 1–6
([ztable](../../gauntlet/results/ztable-2026-11-30.md)); item 7 for the
integers and the strings ([mapstrings](../../gauntlet/results/mapstrings-2026-11-30.md)), a map's values held past the
word not.

## Context

`Array(Int)` is the functions [0, n) → ℤ, and integers.md says "a table's element and a map's value are words by
storage": a *place* chooses the representation, which ADR 0150 forbids everywhere else. So `prefix_sums` over
`Array(Int)` is refused on every target; an export takes `Int` as `*big.Int` and `Array(Int)` as `[]int`, one set with
two meanings; LLVM holds 0..65535 in 64 bits where Go, the JVM and JavaScript hold 16; and a map keyed by strings,
which maps.md refuses, is checked by nothing (below).

## Decision

1. **ρ([0, n) → S) = [0, n) → ρ(S)**: a table is held as ρ holds one element, position by position, on every target.
   Its ladder is the target's own: the narrow carriers, S, U, the double word E where the target has it, then its
   integers of any size, or fixed limbs where it has none. A carrier that is a product of words is flattened by
   currying (products.md), one region and no inner table.
2. **Theorem D′ is unchanged**: one representation for one flow class, the least that holds everything stored there.
   **At a boundary the representation is one the host has**, and it fixes the class. Nothing is converted behind the
   program's back: a table an export returns is the host's integers from its birth.
3. **An export's `Array(Int)`** follows ADR 0147: a parameter is ρ of its set, so the host's integers of any size
   (refused on windows, as `Int` is); a result is ρ of its proven elements. A program that wants words says
   `Array(go.Word)` or a range.
4. **A store is a sink only where the class is fixed** (a declaration, a range, an export). Past the words it is
   reported, and `-words` refuses it.
5. **LLVM declares i16 and i32, signed and unsigned, beside i8**, exports included.
6. **Where a target has no representation the program is refused by name**: an unbounded element on windows, until a
   table inside a table. (Built 2026-12-12, [numerals](../../gauntlet/results/numerals-2026-12-12.md): a table of numerals, each the table's alone or the one zero in
   read-only data, an invariant of the type kept by copying what is not the table's to take. An entry point's stays the word's.)
7. **A map is a finite partial function K ⇀ V for every K with Δ_K** ([0186](0186-equality-is-the-diagonal.md)), its
   values by item 1. Its operations ask for what each needs: read, insert and `len` a dictionary whose equality is Δ_K;
   `keys` the order of K ([0187](0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md)); windows a hash of K
   agreeing with Δ_K. **Until it is built a key that is no integer is refused.**

## Why not

- **The word's table unless the set says otherwise** (finding 119 as it stands): the place chooses.
- **Only the result changes**: the same set at a parameter and at a result would have two meanings.
- **The host's integers for every bounded element past the word**: 439 µs and 20,002 allocations against 26 µs and 1 for
  10,000 sums of 71 bits, hand-written Go (2026-11-29, best of 6, machine not checked quiet). The double word is ρ of
  one such integer, so it is the table's.
- **A flat table converted at an export**: a copy of n elements the program did not write, and two representations of
  one class. (Proposed in the discussion and withdrawn there: the 17× does not reach `prefix_sums`, whose class the
  export fixes.)
- **Narrow elements on LLVM only where a table never leaves**: the place chooses again. C's callers see the width
  change, as Go's and the JVM's already do.
- **A table inside a table on windows first**: nothing else here depends on it.
- **A host lookup per Go map and no `Map(String, V)`**: the lookup declares k ↦ 1 + V, true either way, and no program
  can make such a map. Those lookups wait on item 7 (hamza).

## Consequences

- 32 exports of the book and the examples take `Array(Int)`, and change type.
- The wrong answers this found, ahead of the plan: a map keyed by strings compiles on Go, the JVM and JavaScript, and
  JavaScript's `{}` answers for `toString`, `constructor` and `__proto__`.
- `alloc`'s widths are {1, 2, 4, 8} and 16, and ADR 0097's argument on the zero byte at both layouts is redone.
