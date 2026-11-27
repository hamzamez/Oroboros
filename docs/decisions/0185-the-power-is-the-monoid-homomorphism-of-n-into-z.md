# 0185 — The power is the monoid homomorphism of ℕ into (ℤ, ·)

Date: 2026-11-27
Status: Accepted (the plan's item 4, assessment-2026-11-26 §5: "`^` an IR operation, the monoid
homomorphism ℕ → (ℤ, ·), `where n >= 0`, its interval rule"; hamza, 2026-11-27: "go ahead with item
4"). Amends j.md's J3 (`^` on static integers only). **Built**:
[powers-2026-11-27](../../gauntlet/results/powers-2026-11-27.md).

## Context

`^` was a power of constants, folded by the reader: `2^62`, `10^6`. A power of a variable was
unbound on every target (`2^n` refused, the book's §7.1), and the book said to write a loop. No
host has an integer power: Go and the JVM have none, JavaScript's `**` is a rounded double, and
C's `pow` is a double too.

## The derivation

1. **The operation.** n ↦ xⁿ is the unique monoid homomorphism of (ℕ, +, 0) into (ℤ, ·, 1)
   sending 1 to x: x⁰ = 1, 0⁰ included, and x^(m + n) = x^m · x^n. Its domain is ℕ. A negative
   exponent leaves ℤ (2⁻¹ is no integer), so `n >= 0` is the operation's `where`, owed at every
   call as a divisor's being nonzero is.
2. **Its interval rule.** For k fixed, x ↦ xᵏ is monotone for odd k, and for even k it is the
   square's shape: m^k to M^k, with m the least |x| on the box (ADR 0110). For x fixed, |x|ᵏ is
   monotone in k when |x| ≥ 1, and 0ᵏ ∈ {0, 1}. So over k ∈ [c, d] the extremes lie at
   k ∈ {c, c + 1, d − 1, d}, the two least and the two greatest of each parity. The hull of
   those four images is the image of the box, exact on integer boxes.
3. **Its definition.** The homomorphism gives square-and-multiply, n read in base 2:
   xⁿ = Π x^(2ⁱ) over n's 1-digits. Squaring is guarded by digits remaining. b holds x^(2ⁱ) only
   while 2ⁱ ≤ n, and r holds x^(n mod 2ⁱ).
4. **The lemma.** Every product is x^k for some k ≤ n. For |x| ≥ 1, |x|ᵏ is monotone in k, and for
   |x| ≤ 1 every power is in [−1, 1]. So **|x^k| ≤ max(1, |xⁿ|) = M**. Where the decision bounds
   xⁿ, every product is bounded by the same M, a fact the intervals alone cannot see: r's box grows
   to x^(2ⁱ⁺¹ − 1), past xⁿ. Its contrapositive: a product past the word means xⁿ is past it, so a
   trap on a product is the power's trap, never spurious.

## Decision

1. `^` is a name of Σ_L, declared by the language on every target with `where n >= 0` and no
   template (`emit/target.go`'s `declareLanguagePower`); no target declares it, as none declares
   `round`. A target's own `^` is the host's XOR, reached by spelling as the language's `⊕`.
2. The reducer folds it on closed integers exactly (ADR 0156), past 2²⁰ bits leaving it to the
   program.
3. On the IR it is one operation, `OPow`, decided by the interval rule (2), counted as `·` is.
4. After the first decision of every path that decides a function first (an entry, a program
   function, a definition checked alone; `DecideExpanded`), it is expanded by (3) and decided again.
   Each product carries the lemma's bound [−M, M] (`Stmt.Lemma`), M read off the decision's fact
   for xⁿ and spelled exactly at any size. It is not carried where xⁿ lies in U past S, where the
   decision traps the power or holds it in ℤ. The bound's ends are its loop's widening thresholds.
   The loop takes 63 digits where n < 2⁶³ is proven, so size-change termination proves it.
5. A claim decided at a definition reads the power unexpanded: it is about the value, which (2)
   bounds, and that path chooses no representation.
6. Under `-checked` a term's unproven operation traps by its language operation's checked form
   (`ir/decide.go`), its own name being the IR's.

## Why not

- **A host's power**: none is exact on integers (Go and the JVM have none; JavaScript's `**`
  rounds), and per-host big powers (`math/big`'s `Exp`, `BigInteger.pow`, BigInt's `**`) would leave
  windows' K(ℕ*) with none. The definition is one term on every target, and past the word its
  products are held exactly by the rung, as any product is.
- **The expansion's products decided by the intervals alone**: they cannot see the lemma, and a
  power in the word would be computed in ℤ.
- **The lemma's bound spelled by `factType`**: it clips to the word, and 3¹⁰⁰ was computed in
  words and wrapped (the wrong answer this step first built, caught by its witness).
- **The bound read off the statement's mode**: lowering sets the mode before the decision, and an
  unproven power outside `-checked` keeps it.
- **A loop with no digit cap**: size-change termination does not see a halving (Stein's loops);
  the counter i < 63 makes it plain where n < 2⁶³.
- **The exponent restricted to the word**: xⁿ for n ≥ 2⁶³ is in {−1, 0, 1} for |x| ≤ 1, so ℕ is the
  domain, and an exponent past the word takes the loop without the cap.

## Consequences

- `2^n`, `x ^ n` compile on four targets, in words where xⁿ is proven in the word and in ℤ past it;
  0⁰ = 1, negative bases of both parities, and -checked traps where a product leaves the word.
- The book's §7.1 shows a negative exponent refused and `2^n` computed.
- A one-sided `where` with a constant (n ≥ 0, a shift's count) is decided by the logic, not the
  IR's intervals, which do not read it as a half-line; a definition's parameter set proven at the
  call is not assumed for the operations inside its inlined body. Both predate this decision
  (`<<` meets them alike), and are recorded as owed.
