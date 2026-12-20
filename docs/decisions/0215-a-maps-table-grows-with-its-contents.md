# 0215 — A map's table grows with its contents; its capacity stays a bound

Date: 2026-12-07
Status: Accepted (the algebra's, under hamza's "follow the algebra where it leads", 2026-12-06; reviewed, hamza 2026-12-07:
"keep it"). Built 2026-12-07, [mapgrow](../../gauntlet/results/mapgrow-2026-12-07.md). Amends
[ADR 0120](0120-a-map-on-the-llvm-layer-is-realized-after-the-decision.md) item 1's table size and
[ADR 0121](0121-a-maps-capacity-is-a-claim-on-its-len.md)'s consequence for windows.

## Context

On the LLVM layer a map of capacity c is the table of its cells, n = slots(c) = min{2ʲ ≥ 2c} slots made and zeroed at
`map(c)` (ADR 0120). A capacity is a claim, {m : len(m) ≤ c} (ADR 0121), and a claim chooses no representation (ADR 0208).
Yet this one sizes the table. G4 on windows declares `map(2^20)` and holds 500 words, and pays for 2²¹ slots: zeroed at each
call and scanned by `keys(m)`. At `map(2^12)` the same program is 1.07× its C, against 12.2× (wordview-2026-12-07). Go's map,
the JVM's HashMap and the C reference each grow with what they hold.

## Decision

1. **A map's table is sized by its contents.** `map(c)` makes min(slots(c), 16) slots. An insert first grows the table
   when it would pass load ½: `t₁ = map-grow(t, s)` doubles the slots and reinserts each used one, then the claim is made on
   t₁. The capacity stays the bound: an insert is allowed only while len(m) < c (ADR 0121), so a table grows only while
   n < 2(len(m) + 1) ≤ 2c ≤ slots(c), and n never passes slots(c).
2. **Growth is a homomorphism of the abstraction.** d(t) = {(key(t, s), val(t, s)) : t[(2 + w)s] = 1} is unchanged by a
   rehash, which moves each used slot to a slot of the same key, value and count. The probe's invariant holds too, since
   linear probing into a fresh table leaves no gap before a key it stored. So `map-grow` is the identity on d, and each
   operation's homomorphism (ADR 0120 item 2) holds of t₁ as of t.
3. **`map-grow` is an IR storage operation**, realized after the release pass by a term in the language
   (`realize map_grow = lang.…`, as `release` is). To the release pass it is a move: t₁ is t's successor, as a `set`'s
   result is, wherever its storage now lies (a reallocation). The old storage is given back inside the term. A map's keys
   move with their cells, so the drop glue (containment-research) is the class's, at its last death, unchanged.
4. **What the IR's checks read of it.** W7 counts the grown table a live buffer where the table was one (a lending call's
   rule, `buffers`). A block whose live-buffer result may be storage born inside it is never outlined: a function's table
   result is frozen to its caller unless it is a lent buffer handed back, and the claim stores into the grown table next
   (`yieldsBuffer`). A table never grows past `os.max_len`, compared as `cat`'s join is. That stops it short of slots(c)
   for no program: `map(c)` had made slots(c) slots at once, its size decided inside that bound.
5. **The amortized cost is a constant per insert**: the doublings up to n slots move at most n entries in all (Tarjan
   1985). The cells ever allocated are at most twice the final table's.

6. **Go's map is made for a few** (2026-12-20, [byhour](../../gauntlet/results/byhour-2026-12-20.md)): its size hint is the capacity where the run computes
   one, whose room costs what it was computed of, and a constant's up to 256. `map(2^20)` was a million entries' room there too.

## Why not

- **A header owning a cells region by address**, the map's IR table a fixed {count, slots, address}, growth done in the
  language on raw memory. No new rule for the release pass, but every access becomes a load through the address, all 38
  terms of the realization are rewritten over raw loads and stores, and the cells lose their table's facts. The move in item
  3 keeps the cells a table.
- **A size hint from the program**, `map(c, hint)`. A second parameter for what the contents already say.
- **Grow at a load other than ½.** The probe's expected length at load α is about 1/(1 − α)² (Knuth, vol. 3 §6.4). ½ is the
  load the layout was written for, and other loads are a measurement's to ask.
- **Shrink on removal.** The language has no removal from a map.

## Consequences

- G4 on windows to be measured at parity's neighbourhood: its 2²⁰ claim costs nothing it does not hold.
- A map whose contents reach its capacity allocates about 2·slots(c) cells over its life, where it allocated slots(c)
  once. The time is a constant per insert.
