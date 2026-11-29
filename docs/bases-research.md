# A number has no base: grids, radixes and the field ℚ

2026-11-28. hamza: "can we explore a more general form, because F64 does two things at the same
time. the first is number with point in binary system … the second job it does is the floating part
itself … the ideal general form, will allow us to express numbers in different bases, for both
numbers with a point or without … floating points in both a decimal system, a binary system, 60
system or any other system, the compiler and target system, will use the host native supported ops
like floats, the rest are implemented the best way possible." Then: "write down the research,
connect to the ideas already in float research, show the possible surface changes, what is the one
thing or few things that has to be part of the language for this to work, what are the other stuff
that can be implemented in libraries and target modules."

This note extends [floats-research.md](floats-research.md) (Part II, ADR 0086) and
[spec/numbers.md](spec/numbers.md). It decides nothing; §9 lists the decisions. **Decided 2026-11-28**
([ADR 0188](decisions/0188-the-numeric-sort-is-the-field-q.md)): hamza agreed to §9 as it recommends.

## 1. The question, separated

A binary64 does three things at once, and only two of them are hamza's "two jobs":

| | what it is | binary64's choice | the algebra |
|---|---|---|---|
| **notation** | how a numeral is read and a value printed | decimal in, decimal out | a homomorphism between digit strings and numbers |
| **the grid** | which fractions are exact, "the point" | 2⁻ᵏℤ | a lattice (1/d)ℤ, §2 |
| **the radix of the exponent** | how the grid's spacing scales, "the floating" | ×2 per binade | a scale-invariant set, §3 |

**A number has no base.** 255 and 0xFF are one integer, and 3/4 is 0.75 and 0.11₂ and 0;45₆₀. The
base enters only at the three places above, and each has its own algebra. ADR 0086 already separated
the number (the ring ℤ[1/10]) from the format (F64 a set, `round` its one lossy operation). This note
takes the base out of the number's ring and out of the formats, and finds that one change does it:
**the sort becomes the field ℚ.**

## 2. The point: a grid is a lattice (1/d)ℤ

**Definition.** For d ∈ ℕ⁺, G(d) = (1/d)ℤ = { m/d : m ∈ ℤ }.

**Theorem 1 (the grids are the divisibility lattice).**
1. G(d) ⊆ G(e) iff d | e.
2. G(d) + G(e) = G(lcm(d, e)), and G(d) ∩ G(e) = G(gcd(d, e)).
3. G(d) · G(e) ⊆ G(de).
4. ℚ = ⋃_d G(d), a directed union: every rational lies in G(den x), and any two grids lie in a third.

*Proof.* (1) 1/d ∈ G(e) iff e/d ∈ ℤ. (2) m/d + n/e = (m·e′ + n·d′)/lcm with d′ = lcm/d, e′ = lcm/e; Bézout
gives the reverse inclusion. (3) (m/d)(n/e) = mn/(de). (4) x = p/q in lowest terms lies in G(q), and
G(d), G(e) ⊆ G(lcm). ∎

So (ℕ⁺, |) ≅ the lattice of grids, by d ↦ G(d), and ℚ is its colimit. numbers.md §1 states N = ℤ[1/10]
as the chain N_k = 10⁻ᵏℤ, a filtration by one prime pair; Theorem 1 is that filtration over the
whole divisibility order.

**Theorem 2 (a base is a family of grids, and only its primes matter).** For b ≥ 2,
ℤ[1/b] = ⋃ₖ G(bᵏ) = ℤ[1/rad(b)], where rad(b) is the product of b's distinct primes. A rational p/q in
lowest terms has a terminating base-b expansion iff every prime of q divides b.

*Proof.* G(bᵏ) ⊆ G(rad(b)ᵏ′) for k′ large enough, and conversely, since b and rad(b) have the same
primes. p/q = m/bᵏ for some k iff q | bᵏ. ∎

| base | primes | exact | not exact |
|---|---|---|---|
| 2, 16 | 2 | 1/2, 1/8, 3/4 | 0.1, 1/3 |
| 10 | 2, 5 | 0.1, 1/4, 1/8 | 1/3, 1/6 |
| 12 | 2, 3 | 1/3, 1/4, 1/6 | 0.1 |
| 60 | 2, 3, 5 | 0.1 = 0;6, 1/3 = 0;20, 1/4 = 0;15 | 1/7 |

So "0.1 + 0.2 ≠ 0.3" is Theorem 2 for b = 2: 1/10 has the prime 5 in its denominator. Base 60's
fractions are base 30's, base 16's are base 2's, and base 10's are base 20's.

**Theorem 3 (fixed-point arithmetic is integer arithmetic).** σ_d : ℤ → G(d), m ↦ m/d, is an
isomorphism of groups, and of ordered sets. Under it:
- + and − on G(d) are ℤ's;
- the product is the bilinear map G(d) × G(e) → G(de), σ_d(m) · σ_e(n) = σ_de(mn);
- **division by a constant integer k ≠ 0 is exact**: G(d) → G(dk), σ_d(m) ÷ k = σ_dk(m), an isomorphism.

So every fact and representation the compiler has for ℤ (the intervals, the word, the unsigned word,
the double word, the rung above, ADR 0079's ρ) applies to a grid's numerators unchanged, with the
denominator d a static fact beside them. ir/numbers.go's scaled word is this for d = 10ᵏ; Theorem 3 is
it for every d.

**Mixed radix is a grid.** h:m:s counted in hours is G(3600); degrees, minutes and seconds of arc
G(3600); feet and inches G(12); a price in cents G(100); a time in sixtieths of a second G(60). Knuth,
*The Art of Computer Programming* vol. 2, §4.1, treats mixed-radix notation; the number is in one grid,
and the radix sequence (24, 60, 60) belongs to its notation (§5).

## 3. The floating part: a format is a scale-invariant set

**Definition.** For a radix b ≥ 2, a precision p ≥ 1 and an exponent set E ⊆ ℤ,

```
F(b, p, E) = ⋃_{e ∈ E} bᵉ · { m ∈ ℤ : |m| < bᵖ }
```

with E = [emin, emax] for a float (subnormals at emin as numbers.md writes them), and **E = {e₀}, a
single exponent, for fixed point**: F(b, p, {e₀}) = G(b^−e₀) ∩ (−b^(p+e₀), b^(p+e₀)). So "the point"
and "the floating" are one parameter apart, whether E is a point or an interval, and binary64 is
F(2, 53, …) with both chosen.

| set | b | p | E |
|---|---|---|---|
| F64, F32, BF16, E4M3 | 2 | 53, 24, 8, 4 | binary64's, … |
| IEEE 754-2008 decimal64, decimal128 | 10 | 16, 34 | [−398, 369], [−6176, 6111] |
| cents up to 10¹⁸ | 10 | 20 | {−2} |
| Q15 | 2 | 15 | {−15} |
| sexagesimal seconds of arc up to 360° | 60 | 4 | {−2} |
| a sexagesimal float | 60 | p | [emin, emax] |

**Theorem 4 (every such set is locally uniform, and its rounding is one formula).** For x in the
range of S = F(b, p, E), let E(x) = min(emax, max(emin, ⌊log_b |x|⌋)) and u(x) = b^(E(x)−p+1) (for a
fixed grid, u = 1/d). Then S is u(x)·ℤ on the cell containing x, and for every mode μ,

```
r_S,μ(x) = u(x) · r_ℤ,μ(x / u(x))
```

a tie to even being an even numerator m. *Proof.* Within one exponent's cell the elements are the
multiples of u; the cell's ends are elements. ∎ This is numbers.md §2's procedure (`core/grid.go`),
which states it for b = 2 and for 10⁻ᵏℤ; Theorem 4 is it with b a parameter. Kulisch and Miranker's
semimorphism properties (monotone, a projection, odd for nearest; floats-research §2.2) hold for every
b, so `round(S, e, mode)` keeps its meaning for every format.

**Theorem 5 (the wobble: a radix costs precision).** In F(b, p, E) the relative spacing u(x)/|x| ranges
over (b^−p, b^(1−p)] within one exponent's cell, a factor b. So for the same number of stored bits a
larger radix has a worse worst case: Brent, "On the precision attainable with various floating-point
number systems" (IEEE Trans. Computers, 1973), shows base 2 with a hidden bit the best; Cody and
others measured IBM's hexadecimal floats losing up to 3 bits to it.

| radix | wobble | bits lost at the worst point against binary, same storage |
|---|---|---|
| 2 | 2 | 0 (and the hidden bit is a free bit) |
| 10 | 10 | about 2.3 |
| 16 | 16 | up to 3 |
| 60 | 60 | about 4.9 |

**This is a push back.** A float of radix 60 is well defined and Tier 1, but rarely what a program
wants: sexagesimal is for time, angles and astronomy, which are **grids**, fixed point, where there is
no wobble. A decimal float has a constituency (Cowlishaw, "Decimal Floating-Point: Algorism for
Computers", ARITH 2003, behind IEEE 754-2008's decimal formats: what you see is what you compute over
a wide range); money is a grid, which ADR 0086 already serves.

**Theorem 6 (converting between radixes, Matula 1968).** A value of p digits in base b survives a round
trip through q digits of base d, b and d not powers of one integer, iff d^(q−1) > bᵖ. So binary64 needs
17 decimal digits to print and read back exactly, and a decimal64 needs 55 bits, which binary64 lacks.
Printing and reading in any pair of bases is decided by the same inequality (Matula, "In-and-out
conversions", CACM 1968; Steele and White 1990; Clinger 1990, floats-research §9).

## 4. The sort: ℚ, a field

floats-research Theorem R chose ℤ[1/10] as the least ring containing ℤ, the binary floats and the
decimal numerals. A grid G(3), a base-60 numeral and a base-12 one are not in it. The least ring
containing every grid is ℚ (Theorem 1.4). So:

**Proposal: the sort N is ℚ.** Every value a program has today lies in ℤ[1/10] ⊂ ℚ, so no answer
changes. And the algebra improves:

**Theorem 7 (÷ joins the closed operations).** ℚ is a field, so a ÷ b is exact for b ≠ 0, and = and <
remain decidable (cross-multiplication). floats-research Theorem C listed ÷ among the operations that
leave the ring and must be rounded back; in ℚ it does not leave. What still leaves is √, exp, log, the
trigonometric functions and pow, for which Theorem C, Theorem T (one such operation at the root of each
rounding, by Lindemann–Weierstrass and Ziv's loop) and Theorem D hold unchanged, since ℚ is inside the
algebraic numbers.

**What the objection to ℚ was, and what is left of it.** ADR 0086's "Why not": "a rational's
denominator grows without a bound the facts can give". Theorem 3 splits that:
- ÷ by a **static** rational keeps a static grid: x ∈ G(d) gives x ÷ k ∈ G(dk). Its value is a scaled
  word, like any grid's. Most divisions a program writes are of this kind (an average by a count known
  at the call, a unit conversion, a third, a sixtieth).
- ÷ by a **dynamic** value makes the denominator data, and a loop can grow it without bound: the
  harmonic sum Σ 1/i has denominators of size about eⁿ (Knuth vol. 2, §4.5.1).

The second is the same situation as an integer operation past the word, and ADR 0150 already decided
it for ℤ: **a set is a claim and ρ alone chooses**; an operation past every bounded representation that
reaches no sink is held exactly, in the unbounded representation, and reported, `-words` refusing it
instead. Carried over: a value whose denominator the facts cannot bound is a **rational of any size**
(the host's: Go's `big.Rat`, a pair of `BigInteger`s on the JVM, of BigInts on JavaScript, of limbs on
windows), reported; a program that wants a bounded cost writes a rounding, `round(G(100), a ÷ b)`, and
the rounding of an exact quotient is decided exactly (Theorem T's ÷ case, unchanged).

## 5. Notation: numerals and printing in any base

A positional numeral is the value of a polynomial: d_n…d_0.d_−1…d_−k in base b is Σ dᵢ bⁱ ∈ G(bᵏ).
Reading is a homomorphism from digit strings to ℚ, total and exact; printing in base b with k places
is r_G(bᵏ) followed by the digits, exact on G(bᵏ) and rounded off it, with Matula's theorem saying how
many places a format needs. The digits of the integer part are [radix-research.md](radix-research.md)'s
radix conversion (ADR 0111: a tree of divisions by b^(2^j), Algorithm D at each node), which is base 10
there and any b here. Mixed radix (24, 60, 60) is the same with a radix per place.

The precedent for numerals is Ada's **based literals**: `2#1010.1#`, `16#FF.8#E+2`, bases 2 to 16, with a
point and an exponent, each an exact `universal_real`. And Ada evaluates static expressions in exact
rationals (Ada RM 4.9), rounding only on conversion to a type: ADR 0086's "staging folds exactly",
decades earlier, and an existence proof that ℚ as the static sort is workable. Ada's fixed-point types
take any `'Small`, `for T'Small use 1.0/60.0`: G(60), §2 exactly. Smalltalk writes `16r1F`, Common Lisp
`#36rZZ`, Erlang `16#1F`.

Bases above 36 have no digit alphabet. Sexagesimal is conventionally written in groups: Neugebauer's
notation 1;24,51,10 (YBC 7289's √2, an old Babylonian tablet) puts `;` at the point and `,` between
places.

## 6. Surface changes, in J

What a program could write, every line exact unless it says `round`:

```
use num

// Grids: the point, with any denominator (fixed(d, R) = G(d) ∩ R)
set Cents = fixed(100, 0..10^12)            // today's D(2, 0..10^12)
set ArcSeconds = fixed(3600, 0..360)        // degrees in sixtieths of sixtieths
set Thirds = fixed(3, ..)                   // a third is exact

// Formats: the floating part, any radix (float(b, p, emin, emax))
set Dec64 = float(10, 16, -398, 369)        // IEEE 754-2008 decimal64
// (corrected 2026-11-29: these are last-digit exponents; numbers.md §2 takes the leading digit's, F's and
// IEEE's, so Dec64 is float(10, 16, -383, 384) and F64 float(2, 53, -1022, 1023))
// F64 stays float(2, 53, -1074, 971), F(p, …) stays float(2, p, …): `set F(p, a, b) = float(2, p, a, b)`
// is an abbreviation of the kind ADR 0180 built

// ÷ by a constant is exact, and stays in a grid
fn dms(d ∈ 0..359, m ∈ 0..59, s ∈ 0..59) (ArcSeconds) { d + m ÷ 60 + s ÷ 3600 }
fn mean3(a ∈ Cents, b ∈ Cents, c ∈ Cents) (fixed(300, 0..10^12)) { (a + b + c) ÷ 3 }

// A rounding onto any grid or format, the one lossy operation, unchanged
fn root2() (fixed(60^3, 1..2)) { round(fixed(60^3, 1..2), sqrt(2)) }   // 1;24,51,10, YBC 7289's
fn total(a ∈ Dec64, b ∈ Dec64) (Dec64) { round(Dec64, a * b + 1) }

// Numerals in a base, and printing in one (library functions; §7 leaves the literal syntax open)
x = base(60, array { 1, 24, 51, 10 }, 3)    // 1;24,51,10 = 305470/216000, exact
io.print_line(sexagesimal(root2(), 3))      // "1;24,51,10"
io.print_line(decimal(mean3(1.00, 2.00, 4.00), 2))   // the exact 7/3 rounded to "2.33"

// A dynamic divisor: exact, the denominator data; reported, or bounded by a rounding
fn harmonic(n ∈ 1..100) { loop i = 1, s = 0 { i > n -> s; else -> again(i + 1, s + 1 ÷ i) } }
fn harmonic_cents(n ∈ 1..100) (Cents) { round(Cents, harmonic(n)) }
```

What changes against today:
- `÷` is exact on ℚ and needs no rounding around it (ADR 0086 item 2 put it at a rounding's root);
- `fixed(d, R)` generalizes `D(k, R)` (= `fixed(10^k, R)`) and `Q(k, R)` (= `fixed(2^k, R)`);
- `float(b, p, emin, emax)` generalizes `F(p, emin, emax)` (= `float(2, p, emin, emax)`);
- a numeral in another base: a library function today; a literal form if hamza decides one (§9.3).

Nothing else in the surface moves: `+ − · = <` are ℚ's, `round(S, e, mode)` is ADR 0086's, `/` and `%`
stay ℤ's (truncating), the sets are claims.

## 7. What must be in the language, and what need not be

The test is CLAUDE.md's: what means one thing on every target goes into the language; a host's way of
computing it goes into a target; what is written over the language goes into a library.

**In the language, and only this:**
1. **The sort ℚ, with exact ÷.** It is the one change everything else follows from. The type checker's
   order-sorted signature becomes ℤ ≤ ℚ (numbers.md §1's ℤ ≤ N, N now ℚ); the core's numeral becomes a
   rational in lowest terms (`core/num.go`'s canonical (m, k) generalizes to (p, q)); the reducer folds
   ÷ exactly; a numeral with a point is a constant at sort ℚ, as today at N.
2. **The rounding onto any locally uniform set** (Theorem 4). It is already in the language
   (`round(S, e, mode)`); what changes is the set of S it accepts, the grid procedure taking b and d as
   parameters. Its meaning is unchanged.

**In the compiler, not the surface** (no program writes them):
3. **The denominator fact.** The IR's scale k (numbers.md §5, from v₂ and v₅) becomes a bound on the
   denominator, an element of (ℕ⁺ ∪ {∞}, |), the divisibility lattice with a top:
   - den(a ± b) | lcm(den a, den b); den(a·b) | den a · den b; den(a ÷ k) | den a · |k| for a constant k;
   - the join is lcm, and ∞ means "data";
   - a loop's denominator can climb an infinite chain (x ÷ 2 each step: 2, 4, 8, …), so the analysis
     widens to ∞ at a loop's head after a bounded number of steps, as the intervals widen
     (Blanchet et al. 2003), and a value whose fact is ∞ is §4's rational of any size.
4. **ρ over the denominator**: a scaled word where the numerator's interval and d are bounded
   (Theorem 3), a double where the value is proven in F64, the host's decimal or rational where it is
   the cheapest proven, the rational of any size where d is ∞, reported (ADR 0150's rule).

**Not in the language:**
- **The sets** (`fixed`, `float`, `F64`, `Dec64`, `Cents`, …): definitions in `lib/num.oro`, set-valued
  functions of the kind ADR 0180 built (`set F(x̄) = e`), each checked against the compiler's grid
  procedure on small instances (numbers.md §2, ADR 0035's "a theory checked once"). They wait, as
  today, on J stating a replacement set (ADR 0061); the procedure stands in.
- **Numerals and printing in a base** (`base(b, digits, places)`, `sexagesimal(x, places)`,
  `decimal(x, places)` already, mixed radix `hms(h, m, s)`): functions in `lib/num.oro` over the ring's
  operations and one rounding, exact, the same on every target, as `decimal` is today.
- **A literal syntax** for based numerals: lexical, so the language's if it exists (ADR 0067), but not
  needed for any of this to work: `base(60, …)` with constant arguments folds to the exact rational at
  compile time (staging is exact, ADR 0009).
- **The realizations** (ADR 0088, 0089): each target states how it computes a rounding onto a format
  and the ring's operations on a representation, by a declaration's `ensure`:

| | Go | JVM | JavaScript | LLVM / windows |
|---|---|---|---|---|
| a grid G(d), bounded | the word | `long` | Number, or the pair | i64 |
| float(2, 53), float(2, 24) | `float64`, `float32` | `double`, `float` | Number, `Math.fround` | double, float |
| float(10, 16), float(10, 34) | the language's term | `BigDecimal` and `MathContext.DECIMAL64`/`128`, where measured faster | the language's term | the language's term |
| float(b, p), other b | the language's term | the same | the same | the same |
| ℚ, the denominator ∞ | `big.Rat` | two `BigInteger`s | two BigInts | two limb numerals |

  "The language's term" is a significand in a word and an exponent, over the integer operations: a
  decimal64's 16 digits fit in 54 bits and its products in the double word E every 64-bit host has
  (ADR 0149), the quotient and remainder by 10ᵏ by multiply-high (ADR 0138). It is written once, in
  the language, in `lib/num`, as K(ℕ\*) is (ADR 0099). Whether `BigDecimal`, which allocates at every
  operation, beats it on the JVM is a measurement (ADR 0008).

## 8. What floats-research becomes

| floats-research / ADR 0086 | here |
|---|---|
| G1, Theorem R: the sort ℤ[1/10] | the sort ℚ (Theorem 1.4); ℤ[1/10] is the sub-ring a decimal program reaches |
| G2: `round(S, e, mode)` the one lossy operation; ÷ at a rounding's root | unchanged for √, exp, log, trig, pow; **÷ is exact** (Theorem 7) |
| G3: the facts are the interval and v₂, v₅ | the interval and the denominator in (ℕ⁺ ∪ {∞}, \|) |
| G4: a rounding realized as cheaply as its term allows | unchanged, with decimal formats and rationals added to the table |
| G5–G7: accuracy a claim; IEEE's arithmetic a scope `round(F64) { … }`; no NaN, ∞, −0 | unchanged; `round(Dec64) { … }` is the same scope for decimal64 |
| §8.1: "division is not closed: 1/3 ∉ Dec … leaves Dec for ℚ" | ℚ is the sort, so 1/3 is a number and G(3) a grid |
| §8.2: decimal floating point "a format like §2's, available later as one" | float(10, p, E) (§3) |
| numbers.md §1: N filtered by the chain 10⁻ᵏℤ | ℚ filtered by the divisibility lattice (Theorem 1) |
| numbers.md §2, `core/grid.go`: a grid locally u·ℤ | Theorem 4, the same formula with b a parameter |
| Theorem T: one non-closed operation per rounding | unchanged; ÷ no longer counted among them |
| Theorem D: every answer a function of the inputs | unchanged |

## 9. Decisions for hamza

1. **The sort: ℚ** (recommended), its ÷ exact, every grid a set of it. Or keep ℤ[1/10] and add primes
   one at a time (ℤ[1/30] for base 60, …): each addition is this note's argument again, for less.
2. **A dynamic denominator: held exactly and reported** (recommended, ADR 0150's rule carried over), or
   refused unless the program writes a rounding or consents with a set.
3. **A literal syntax for a based numeral:** none yet, `base(b, digits, places)` in the library
   (recommended until a program needs a literal); or Ada's `b#digits.digits#` for b ≤ 36 with a grouped
   form for larger bases (`60#1;24,51,10#`, Neugebauer's separators).
4. **The names:** `fixed(d, R)` and `float(b, p, emin, emax)`, with `D`, `Q`, `F` and `F64` kept as
   abbreviations of them (recommended).
5. **Decimal floats: when a program needs them** (recommended, a trigger), or now with the sort.
6. **Order**, if 1 is taken: the sort and the denominator fact first, with the conformance cases
   (÷ exact, 1/3 + 1/3 + 1/3 = 1 on every target, `dms` above in a word); then `fixed(d, R)` and
   `sexagesimal`, with YBC 7289's 1;24,51,10 as the first program; then the rational of any size and its
   report; then `float(b, …)` when a program asks.

## 10. Not here

- **Interval and ball arithmetic as numbers** (floats-research §14.7: error is a claim, not a value).
- **p-adic numbers**: a different completion of ℚ, with no program asking.
- **Base-b integers' digit operations** (a base-10 digit sum as a primitive): a function over `/` and
  `%`, a library's.
- **Continued fractions** as a representation of ℚ: printing's, if a program wants convergents.
- **Balanced ternary and other signed-digit systems**: notation for a value of ℤ or a grid, a printer's.
