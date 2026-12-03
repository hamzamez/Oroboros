# The theory's orders are S's: the translated order and the decided one (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 4, toward the JVM by the theory. reciprocal-2026-12-03 left
`cmp` 1.14× on the JVM by the theory, and its text showed why.

## The algebra

The double word's theory is written once for every target, so a digit read signed, σ(u) = ((u + 2⁶³) mod B) − 2⁶³, is
arithmetic there, and its instances compare digits by U's order. Inlined, the reducer cancels σ's two −2⁶³ in σ(a) < σ(b), a law
of ℤ. That leaves u64-of(a + 2⁶³) <ᵤ u64-of(b + 2⁶³): two translations compared unsigned, which the JVM printed as
`compareUnsigned` of two sums C2 does not cancel. Three laws apply on IR_P (`ir/thlaws.go`, after the expansion):
- **The translated order.** x ↦ x + 2⁶³ mod B carries S's order onto U's, so for x, y ∈ S, u64-of(x + 2⁶³) <ᵤ u64-of(y + 2⁶³) ⟺
  x < y, and against a constant c it is x < σ(c − 2⁶³).
- **The decided order.** 0 is U's least element: x <ᵤ 0 is false, 0 ≤ᵤ x true. That is `lts` at the constant digit 0.
- **𝔹's guarded choice.** if c then k else k = k; if c then true else false = c; a branch whose two arms yield one constant
  yields it, its arms' π-parameters going with them. These are what the decided order leaves.

A closed value of U is read exactly (its constants, the rows' conversions, U's ring operations). Only a comparison no π is
justified by is rewritten, so every branch keeps its relation (W6). The laws hold for every printer; only Go runs the expansion
today.

## What was measured

- **Go's `cmp`**, machine code (`go build -gcflags=-S`): 27 instructions → 22, 91 bytes → 61. The translation's two `MOVQ`, an
  `ADDQ` and a `CMPQ` are gone, and the branches are three signed ones (`JLT`, `JGT`, `JLS`) where there were four. Every path
  runs fewer instructions: no slower by its form. Accepted.
- **The JVM by the theory** (the expansion's switch, not committed): `cmp` reads `v41 < 0` where it read `compareUnsigned(v41 +
  −2⁶³, 2⁶³) < 0`. What remains in its text are the JVM printer's own missing laws, the Go printer's of readonce and
  printerlaws: 2⁶⁴ − 1 by its spine, `l & (2⁶⁴ − 1)`, `(h >> 0)`, the bound copies.

## Paid and bought

- **Emitted text**: `double-word` on Go (`GenCmp`), accepted with the machine code above. Chapter 7's `compare.oro` listing and
  its sentence on the flip: "a high digit is read signed by flipping its top bit" is now "a pair is negative exactly when its
  high digit, read signed, is, so `d < 0` is `v25 < 0`" (exchange L28).
- **Proofs**: unchanged. The IR's operation count 559,827 → 559,821, the translations' gone.
- **Compiler lines**: `ir/thlaws.go` +200. Planted fault `PlantTheoryOrdersKept`, witnessed by `TestTheTheorysOrdersAreS`.

## Not built

- The JVM printer's laws (fold, identity, the shift by zero, a copy as a rename), then the JVM by the theory.
