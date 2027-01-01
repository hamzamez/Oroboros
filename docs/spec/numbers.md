# Numbers: the field ℚ, its sets and its rounding

Status: **rewritten 2026-11-29 for the sort ℚ** ([ADR 0188](../decisions/0188-the-numeric-sort-is-the-field-q.md)),
which amends ADR 0086. **Built** ([quotients-2026-11-29](../../gauntlet/results/quotients-2026-11-29.md),
[rational-2026-11-29](../../gauntlet/results/rational-2026-11-29.md)): the sort, `÷`, `fixed(d, R)`, the denominator
fact, the scaled word for any denominator and the rational of any size (§10's steps 1, 2 and 4, and 3's set). `float(2, p, emin, emax)` inside F64 is built
([ADR 0291](../decisions/0291-a-format-within-f64-is-a-set-held-as-a-double.md), 2026-12-24). **Not
built**: a `float` outside F64, numerals in a base, a number in a table, a map, a cell or a host call; each says so in its place.
This file says what a number
means on every target, independently of any. [floats-research.md](../floats-research.md) and
[bases-research.md](../bases-research.md) are the derivations. Where this file and the code disagree on what
is built, this file is the specification and the code is wrong.

## 1. The sort

**N = ℚ**, the field of fractions of ℤ. +, −, · and ÷ (b ≠ 0) are N's, all exact, and = and < are decidable
(cross-multiplication). Every binary float, every decimal numeral and every fixed-point grid is in it.

**N is the directed union of its grids.** For d ∈ ℕ⁺ let G(d) = (1/d)ℤ, a free ℤ-module of rank one. Then
G(d) ⊆ G(e) iff d | e, G(d) + G(e) = G(lcm(d, e)), G(d)·G(e) ⊆ G(de), and ℚ = ⋃ G(d) (bases-research
Theorem 1): the grids are the divisibility lattice (ℕ⁺, |). Each x ∈ N lies in a least one, G(den x), and has
a unique **canonical form** (p, q): x = p/q, q ≥ 1, gcd(p, q) = 1, q = den x.

**The checker's signature is order-sorted** (Goguen and Meseguer 1992): two sorts, ℤ ≤ N.
- ℤ is a subring, so +, −, · are declared at ℤ×ℤ→ℤ and N×N→N, which agree on ℤ (monotonicity).
- **÷ is declared at N×N→N alone**: 6 ÷ 2 is the number 3 at sort N, since a term's sort is not its value.
- = and < are N's, on either sort.
- `/`, `%`, `mod`, `& | ⊕ ~ << >>`, an index, a length and a count are ℤ's only.
- A term's sort is its least sort, and a variable's is the join of every value it is bound to. So
  `loop s = 0 { … again(s + a[i] * b[i]) }` gives s the sort N.

No other numeric sort exists. F64, the grids and the ranges are **sets** (§2). A set never chooses a sort,
except as §3's least-sort rule says.

**A literal is an element of N, exactly**: `3`, `0.1`, `1e-3`, `2.50` and hexadecimal integers. The
core holds its canonical form (`core/num.go`). A literal is never rounded unless the program writes a
rounding. **A numeral in another base is a value, not a literal** (ADR 0188 item 3, [numbase](../../gauntlet/results/numbase-2026-11-30.md)): `num.base(b,
digits, places)` is Σᵢ digits(i) · b^(len − 1 − i − places), exactly, each digit owed below b, and `num.sexagesimal(x, places)`
its base-60 numeral. Horner's scheme, bounded in the word; of constants it is computed while compiling (§4: a closed loop whose
state stays static is run by staging, ADR 0217, and ℚ's constants are folded, ratfold-2026-12-08).

**A numeral with a point or an exponent is a constant declared at sort N**, even when its value is an
integer. An order-sorted signature may declare a constant at a sort above its least one (Goguen and
Meseguer 1992), and Haskell's `0.0 :: Fractional a` against `0 :: Num a` makes the same distinction.
- `2.0` and `2` are the same element, but only `2` is also declared at ℤ, so `a[2.0]` is refused.
- An integer literal is declared at ℤ and so, by ℤ ≤ N, at N too: `s = 0` may begin a sum of numbers
  (§3, built in step 3).

## 2. Sets

Each of these is a set of N, with a characteristic function the compiler decides exactly. Their
definitions belong in `lib/num.oro`, with a test checking the compiler's procedure against each
definition on a small instance (ADR 0035's "a theory checked once").

**Built so far, and what waits** (grids-2026-11-01, image-2026-12-12): D(k, R) is its definition, `set { m ÷ 10^k : m ∈ … }` (ADR 0229), one type by
either spelling (`TestTheDecimalsAreTheirDefinition`). F(p, …) is the image { m·2^(e−p+1) : m, e }, whose variable is in an exponent, which no
procedure here decides, and its separation form needs a logarithm. So for it
**one procedure decides every grid** (`core/grid.go`), and its test stands in for the library's
definition: `TestTheGridIsItsDefinition` enumerates F(3, −2, 2) from the definition above and checks
every mode at every quarter of the finest spacing, and `TestF64IsBinary64` checks the p = 53 instance
against the host's binary64. The procedure is the cell's algebra. A grid is **locally uniform**: x lies
in a closed cell whose ends are in G and on which G is u(x)·ℤ, u = 1/d on G(d) (1 on ℤ), and
b^(E−p+1) on float(b, p, emin, ∞) with E = max(⌊log_b|x|⌋, emin). So r_G,μ(x) = u·r_ℤ,μ(x/u) for every mode,
a tie to even being m even in the cell's generator (bases-research Theorem 4). Built for ℤ, for u = 1/d by the IR and for b = 2, p = 53.

| set | definition | grid G and bounds |
|---|---|---|
| `lo..hi` (integers) | {n ∈ ℤ : lo ≤ n ≤ hi} | G = ℤ |
| `fixed(d, lo..hi)` | {x ∈ G(d) : lo ≤ x ≤ hi} | G = G(d) |
| `D(k, R)`; `Q(k, R)` (not built) | `fixed(10^k, R)`, `fixed(2^k, R)` | abbreviations |
| `float(b, p, emin, emax)` (built where it lies in F64) | {m·b^(e−p+1) : \|m\| < bᵖ, emin ≤ e ≤ emax} | G = float(b, p, emin, +∞); bounds ±(b − b^(1−p))·b^emax |
| `F(p, emin, emax)` | `float(2, p, emin, emax)` | an abbreviation |
| `F64` = `F(53, -1022, 1023)` | binary64's finite values, subnormals included, one zero | as above |
| `F32` = `F(24, -126, 127)` | binary32's | as above |
| `{x ∈ S : φ}` | separation (ADR 0084) | S's grid, φ's interval |

**The exponent of `float` is its leading digit's**, IEEE 754's emin and emax, as F's was: binary64 is
float(2, 53, −1022, 1023) and decimal64 float(10, 16, −383, 384). With e₀ = e − p + 1 the exponent of the
last digit, the same sets read [−1074, 971] and [−398, 369]. (bases-research §6 wrote those two beside F's
abbreviation, which reads the first; ADR 0188 item 4's `F(p, a, b) = float(2, p, a, b)` decides it.) `float`
with emin = emax is a grid between two bounds.

**Every set a rounding targets is S = G ∩ [a, b]**, a grid restricted to an interval. A rounding onto
any other set is refused, saying which.

**A separation of F64 by constant bounds is F64 ∩ [lo, hi]** (`core.SeparatedGrid`): `set { x ∈ F64 :
a <= x && x <= b }` has the characteristic function χ_F64 ∧ a ≤ x ∧ x ≤ b, and that set has one
spelling by the Galois connection of G ↪ ℚ: **G ∩ [a, b] = G ∩ [⌈a⌉_G, ⌊b⌋_G]**, ends in G, so two
spellings of one set are one canonical type, `f64 LO HI`. A strict bound is the adjunction once more:
x < b is x ≤ the greatest element below b. An end not written is F64's own, ±MAX. The reader gives it
that form wherever a set may stand: a binder's set, a table's element, a named set. Any other formula
stays a separation.

**A separation of ℤ by bounds is its range**, ⌈a⌉..⌊b⌋, by the same adjunction: `{ y ∈ Int : y >= 0 }`
is `Nat`. It waited on a result in a range with an infinite end being a claim, which it was not until
ADR 0087 (resultclaim-2026-11-02).

## 3. Rounding, the one lossy operation

For a grid G, closed and discrete, and x ∈ ℝ, let ⌊x⌋_G = max{g ∈ G : g ≤ x} and
⌈x⌉_G = min{g ∈ G : g ≥ x}. Then **r_G,m(x)** is:

| mode `m` | r_G,m(x) |
|---|---|
| `'down` | ⌊x⌋_G |
| `'up` | ⌈x⌉_G |
| `'zero` | ⌊x⌋_G if x ≥ 0, ⌈x⌉_G otherwise |
| `'away` | ⌈x⌉_G if x ≥ 0, ⌊x⌋_G otherwise, on a tie or not |
| `'nearest` (the default) | the nearer of the two; on a tie, the one whose last digit is even (m even in G's canonical generator) |
| `'half_away` | the nearer; on a tie, away from zero (commerce's rounding) |

Each is a **monotone retraction** onto G: x ≤ y ⇒ r(x) ≤ r(y), and r(g) = g for g ∈ G.

- **`round(S, e)` and `round(S, e, m)`** with S = G ∩ [a, b] is r_G,m(e), with the **obligation**
  a ≤ r_G,m(e) ≤ b. For F64 under `'nearest` this is exactly IEEE 754's "the result is finite".
- **`'sat`** is clamp_[a,b] ∘ r_G,nearest, total, with no obligation.
- **Least sort**: ℤ if G ⊆ ℤ, else N.
- **Integer division is a rounding**: `a / b` is r_ℤ,zero(a ÷ b), `a % b` is a − b·(a / b), and both
  need a, b ∈ ℤ and b ≠ 0. `3.5 / 2` is refused, pointing to `3.5 ÷ 2`.

**`a ÷ b`** (ASCII `\div`) is N's own, with the obligation b ≠ 0, and stands anywhere (ADR 0188). Its laws
are the field's, with no rounding in them: (a ÷ b)·b = a, a ÷ b = a·(1 ÷ b), (a + b) ÷ c = a ÷ c + b ÷ c.

**The operations that leave N** are written only as the root of a rounding's argument, one per rounding
(Theorem T): **`sqrt(a)`**, with the obligation a ≥ 0, and the transcendentals.

In a claim they may stand anywhere, because the logic never prints. The transcendentals are specified
(floats-research §14.3) and **not built**: a program naming one is refused, saying so.

**`round(S) { body }`** is a static, lexical scope. D rewrites, inside `body` only:
- every `a + b`, `a - b`, `a * b` and `a ÷ b` to `round(S, …)` of it;
- every `sqrt(a)` to `round(S, sqrt(a))`;
- every literal not in S to `round(S, literal)`.

Comparisons, integer operators and calls are not rewritten, nothing outside `body` is, and a rounding
the program wrote inside is its own, its argument left as written. **The scope rounds N's operations:
a rewritten operation whose least sort is ℤ is the identity** (`(round S e m scope)`, decided on the
IR's least sorts and, conservatively, on the residual), so a loop index inside the scope stays an
integer. This is IEEE's reading, where an integer operation is not a floating one, and it keeps the
sorts stable: round(S, t) has sort N exactly when t has, so the rewrite changes no operation's sort.
Being a rewrite of what is written and no operation on a value, it may stand in a tail and hold a jump (ADR 0328):
`round(S) { again(a, b) }` is `again(round(S) { a }, round(S) { b })`.

## 4. Every answer is a function of the inputs

Every operation is N's (exact), a rounding of an N-term, or a rounding of one √ of an N-term, so the
program's value is a function of its inputs (Theorem D). Staging folds a constant rounding exactly: a
rounding of a literal, or of a term of literals, is computed when compiling, by exact rational
arithmetic, and the result is a literal (ADR 0009).

## 5. Facts and representations

Each value of sort N has two facts: its **interval**, and its **denominator** δ ∈ (ℕ⁺ ∪ {∞}, |), the
divisibility lattice with a top, read as x ∈ G(δ), where ∞ says nothing. Its transfers are Theorem 1's of §1:

| operation | δ |
|---|---|
| a constant p/q | q |
| an integer | 1 |
| a + b, a − b, a join, a conditional | lcm(δ_a, δ_b) |
| a · b | δ_a · δ_b |
| a ÷ b, b a constant p/q | δ_a · \|p\| (q multiplies the numerator) |
| a ÷ b, b = n/δ_b, n's interval in [−N, N] without 0 | δ_a · lcm(1, …, N) |
| a ÷ b, otherwise | ∞ |
| round(fixed(d, R), e) | d |
| round(float(b, p, emin, emax), e) | b^max(0, p − 1 − emin) |

*The divisor's row.* x = a ÷ (n/δ_b) = a·δ_b/n, so den x | δ_a·|n|. |n| ranges over a finite set, and its least
upper bound in the divisibility order is the set's lcm, which divides lcm(1, …, N). It is useful only for a
small N (lcm(1, …, 37) is past 2⁵²), which the cap decides with no threshold of its own.

**The cap.** δ past the word's greatest magnitude W is ∞, which is sound (∞ is the top) and gives up a little:
m = x·δ in the word would mean |x| < 1 for every value of the class. It also ends every climbing chain at a
loop's head: a proper multiple is at least double, so a chain below 2⁶³ has at most 63 steps, and the
analysis may widen to ∞ sooner.

**The decimal scale is this fact on a chain.** σ ≤ k is δ | 10ᵏ, its transfers, max and +, the lattice's lcm
and product on powers of ten. A numeral differs: 2.50's canonical form is 5/2, so δ = 2 where σ gave 10. The
answer is the same and the scale smaller.

ρ chooses, cheapest first:

| proven | representation | operations |
|---|---|---|
| ℤ, inside the word | the word | today's |
| δ = s < ∞ and x·s inside the word | **the scaled word**: m = x·s, d(m) = m/s (ADR 0083's (H, d)) | expanded on the IR into integer operations on m (§6.1), proven by the decision |
| ∈ F64 | **a double** | a rounding realized by a target declaration (§6.2); = and < native |
| δ = s < ∞, x·s past the word | the rungs of x·s, ADR 0079's ρ on the numerator | §6.1's expansion, its integers ρ's |
| otherwise | **the rational of any size** (§6.4), reported | the host's, or two integers |

The last row is ADR 0150 carried over (ADR 0188 item 2): **a value past every bounded representation that
reaches no sink is held exactly and reported**, and `-words` refuses it. It covers an unrounded term of doubles
too, whose δ is past the cap: floats-research's exact interior (step 2) is then this row's optimization, not a
refusal's cure. *Built*: every row. The cap
built is 10³⁰ (`maxDenBits`), since row 4's numerators pass the word; the divisor's row is built for an integer of at
most 65 values whose lcm is in the word, the set proven on the rewritten function.

**A double's facts are an interval of reals with double ends** (`ir/doubles.go`), each operation's
ends rounded outward (Moore 1966), the realized rounding of [lo, hi] being [lo, hi] itself, since r
is monotone and fixes the ends. Every element of F64 lies in [−MAX, MAX], so that is a double's ⊤, by
induction over an execution once every obligation is proven. A guard narrows closed: over the reals
x < c gives x ≤ c, never c − 1. The overflow obligation of `round(F64, t)` holds when t's interval lies
in [−MAX, MAX], since the nearest rounding overflows only from 2¹⁰²⁴ − 2⁹⁷⁰.

*Revised in step 1 part 4*: this section first gave a magnitude exponent, |x| ≤ 2ᵉ. The interval is
finer at no cost, and the exponent's loop rule, e(x) = max(e(x₀), e_y + t) + 1, is false for a rounded
accumulator: each rounding may add a relative 2⁻⁵³. The rule that holds is Theorem A.

**Lemma.** For q ∈ F64 and r the nearest rounding onto F64, |r(q ± y) − q| ≤ 2|y|, and |r(q·y)| ≤ |q|
when |y| ≤ 1. *Proof.* r(v) is an element of F64 nearest v, and q is one, so |r(q ± y) − (q ± y)| ≤ |y|;
for the product, |q·y| ≤ |q| ∈ F64, and r is monotone, odd and fixes F64. ∎ No relative error is used,
so it holds below the normal range and at every magnitude.

**Theorem A.** Let a loop take at most T back edges, and let every continue pass for p a value built
from p by a chain of such roundings, each addition's other operand bounded by its sup |y| at every
iteration, and set β = 2·Σ sup|y|. Then |p| ≤ |p₀| + T·β at every iteration. *Proof.* By the lemma one
iteration moves |p| by at most β; induct on the back edges taken. ∎ It is Theorem 1 of ir.md §7 for a
step the rounding perturbs. T is the integer analysis's trip bound, and when the loop has none, or the
chain multiplies by more than 1, the accumulator's bound is F64's own and its obligation fails.

## 6. Realization

### 6.1 The scaled word

Each operation on scaled values is a law of N under d(m, s) = m/s, with s the static denominator chosen for
each value:

| operation | expansion |
|---|---|
| a + b at s = lcm(s_a, s_b) | m_a·(s/s_a) + m_b·(s/s_b) |
| a · b | m_a·m_b at s_a·s_b |
| a ÷ k, k a constant p/q | m_a·q·sgn(p) at s_a·\|p\| |
| a ÷ b, b's numerator in a finite set of lcm L (§5) | m_a·s_b·(L / m_b) at s_a·L, that division exact |
| a < b, a = b | at s = lcm: m_a·(s/s_a) < m_b·(s/s_b) |
| round(fixed(d, R), a, m) | q = r_ℤ,m((m_a·d) ÷ s_a) at d, the factor gcd(d, s_a) taken out first |
| round(fixed(d, R), a ÷ b, m) | q = r_ℤ,m((m_a·s_b·d) ÷ (m_b·s_a)) at d, the constants' common factor taken out first |

r_ℤ,m(u ÷ v) on integers is **integer division with a mode**, from `/` and `%`: each mode corrects the
truncated quotient by the remainder's sign and size (`'nearest` compares 2|r| with |v|). Every
operation the expansion writes is an integer operation, so the decision then proves it inside the word,
or refuses the program. That is the soundness argument, the same as `ir/pairs.go`'s.

**A table of numbers** (ADR 0318) is the table of their numerators over one denominator, by the same least fixed point: a value stored is brought to the table's scale, an entry read is at it, and two
names of one storage, at a join, a store, a freeze or a segment, are equated. A declared grid, `Array(D(2, 0..1000))`, is the denominator, and a table on another is refused. A claim reads `t[i]` as
m[i]/s. A map's values and a cell a host writes are integers still.

### 6.2 Doubles: a rounding realized by a declaration's `ensure`

A double represents F64 by the abstraction function d(x) = the real a finite binary64 x denotes: onto
F64, with d(−0) = d(+0) = 0. IEEE 754 compares finite values as reals (§5.11), so **N's order and
equality on two doubles are the host's comparisons, and negation is the host's**, F64 being closed
under it. Every other operation leaves F64 and stands only under a rounding.

A target declaration with `ensure r == round(F64, t)`, where t is a ring term over its parameters
with at most one ÷ at its root, **realizes** that rounding: the equation round(F64, t) = f(x̄), read
right to left (`ir/doubles.go`). Go, the JVM, JavaScript and LLVM each declare `fadd`, `fsub`, `fmul`,
`fdiv` and `fint` (`targets/*/`, LLVM's in `instructions.oro`, llvm.md §3b), IEEE's nearest-even
operations and the conversion of an integer in ±2⁵³, on JavaScript of its word, ±(2⁵³ − 1) (a declaration's set past
every word is refused, pastword-2026-11-29).
- **The match is modulo the commutativity of + and ·**, sound because the program's term is an exact
  N-term and a ring identity preserves its value.
- **A pattern's variable binds a leaf**: a value no operation of N defines. A double binds as it is,
  an integer by the conversion (its obligation: |n| ≤ 2⁵³), and a constant only when it is a double,
  so `round(F64, x + 0.1)` is refused, and `round(F64) { x + 0.1 }` rounds the literal first.
- **No match: refused**, naming the term. No target declares a fused multiply-add yet, so
  `round(F64, a * b + c)` is refused on all three.
- **Two roundings are two calls, and never one**, because an inner rounding is a leaf. A double
  rounding the host would fuse is prevented by the declaration's template: Go's specification lets
  `x*y + z` fuse "possibly across statements" unless a conversion rounds the product, so Go's `fmul`
  is `float64(${a} * ${b})`. Java (strict since 17) and JavaScript never contract.
- **A rounding of constants is folded when compiling** (§4), by exact rational arithmetic, to the
  nearest double, a tie to the even one. One past F64 is refused.
- **A comparison of a double with a constant is exact**, by a Galois connection: the inclusion
  ι : F64 ↪ ℚ has both adjoints, ι(x) ≤ q ⟺ x ≤ ⌊q⌋ and q ≤ ι(x) ⟺ ⌈q⌉ ≤ x, so x < q is x ≤ ⌊q⌋ when
  q ∉ F64, x = q is false there, and a constant past ±MAX gives a constant truth. A comparison of a
  double with an integer converts the integer (|n| ≤ 2⁵³); with any other term of N it is refused.
- **Only `'nearest`.** IEEE's directed modes are the host's dynamic state, so `round(F64, e, 'down)`
  is refused; the error-free transformations that would realize it are not built.

The obligations are decided on §5's domain: each rounding's term within ±MAX, each ÷'s divisor away
from 0, each conversion's integer in ±2⁵³, a rounding onto F64 ∩ [lo, hi] inside it, a declared result
F64 ∩ [lo, hi] at its definition, and a parameter F64 ∩ [lo, hi] at every call (ADR 0028). An export's
F64 is assumed of its arguments.

**A format within F64** (ADR 0291), `set F32 = float(2, 24, -126, 127)`, C's `float`, which `lib/num` names `num.F32`: a set of numbers and no sort, its elements held as doubles and narrowed where C has a `float`, at a call, in a struct
and in a cell, and in a table on windows, four bytes an element (llvm.md §4). x ∈ F is an obligation beside x's interval, decided by the format of what x is made from (`ir/format.go`): what a rounding onto F gives, a constant of it, an integer n with |n| ≤ 2ᵖ, a negation, a join, an element of a table of these.
- **round(F, a ∘ b) for a, b ∈ F and ∘ one of + − × ÷ is the double's operation, rounded onto F**, which is the one rounding where 53 ≥ 2p + 2 (Figueroa 1995), with the exponents' own condition for what is subnormal in F. Of two doubles that are not in F it is two roundings and not always the one, so it is
  refused: `round(F32, a * b)` of doubles says to round each onto F32 first, or to write `round(F32, round(F64, a * b))`.
- **An operand of such a rounding may be a number of F by a power of two**, `round(F32, 640 - x * 0.5)`, 2^±64 at the most: F64 holds it exactly, and the two roundings are one still, where one operand of a sum is so, and either or both of a product or a quotient (`ir/format.go`, `innocuousScaled`, with the proof). Of a sum of two it is false:
  2^−150 + 2^−210 is nearer 2^−149, and F64 rounds it to 2^−150, a tie. In F64 itself `x * 0.5` is not exact of every x, so `round(F64, a - x * 0.5)` is two operations and says so.
- **An integer where a double is asked is the number it is**, by the inclusion of ℤ ∩ F in F: beside a number of F in a rounding or a comparison, chosen by an `if`, carried by a loop, put in a table, given to a function or answered by one. It is owed to be proven within ±2ᵖ, 2²⁴ for `float` where
  that is the target's own conversion and 2⁵³ where F64's is, the largest interval of integers that lie in the format. Past it the conversion would round, which a program writes: `round(F32, n)`.
- A `float` past F64, `fp128`'s or a decimal one, is refused saying so.

**A host whose operation is nearly the rounding** does not realize it, since `round(F, t)` is one number. It is a function of the host's, whose `ensure` says how near it is, and a program that is content with that calls it by its name:

```
pub fn over(a ∈ F32, b ∈ F32) (r ∈ F32) pure where 0 <= a && 0.5 <= b
    ensure (a ÷ b) * (1 - 1 ÷ 2^21) <= r && r <= (a ÷ b) * (1 + 1 ÷ 2^21) { host expr "${a} / ${b}" }
```

This is the standard model of an inexact operation, fl(t) = t(1 + δ) with |δ| ≤ ε (Higham 2002, §2.2), and *within k units of the last place* is |δ| ≤ k · 2^(1−p) wherever the result is not subnormal. Each end is an interval's, rounded outward, so what is known of r is exact in neither direction and true in both. Where a may be below 0 the two ends change places, and
the promise is the one or the other, `0 <= a && … || a <= 0 && …`.

**In a claim** a double is an integer of the grid it lies in: φ(x) = x·u, with u a multiple of 2¹⁰⁷⁴, embeds (F64, +, ≤) in (ℤ, +, ≤), an integer n beside it is n·u, and Presburger's procedures decide a
linear claim of the two (`ir/dgrid.go`, [doubleclaim](../../gauntlet/results/doubleclaim-2026-12-24.md)). A product of doubles, and the host's double (§6.3), are terms of which nothing is known.

### 6.3 The host's double

LLVM's are two, `llvm.double` and `llvm.float`, C's: a number given at `llvm.float` is owed to be in float(2, 24, −126, 127), and `num.of_double` leads back from both.

A host's double is a set of its own, `go.float64`, `java.double` and JavaScript's `js.number`: it holds NaN, ±∞ and
two zeros beside F64's values. **F64 ⊆ it**, an axiom of each target's file, so a number is given to the host as it is,
and an integer as `round(F64, n)`. What a host's function answers is in the host's set, unless its documentation says
the answer is finite (`rand.Float64`, `Math.PI`, WebIDL's `double`), which is then F64.

**A host is given the one zero** (`ir/onezero.go`). F64 has one 0 and a host's double two, so a number that may be held as −0 is
given as `x + 0`, which is +0 there and x elsewhere (IEEE 754 §6.3): to a host's function, to a value of the host's own set, by a
function the host runs, and as an exported result. It was `math.Signbit(z)` true where z == 0. A host's own operator written by
its name (``go.`f*` ``) is given the number as it is held, and so are a table's elements.

The language's operations and its `==` read no host's double, NaN being in no order and not equal to itself. The refusal
names the way back, **the decode `num.of_double(x)`**, an `Option(F64)`: none at NaN and ±∞, and −0 read as 0.
**A table of them is read by `num.numbers(S, t)`** (ADR 0322), an `Option(Array(S))`: none where one of them is no number, each one rounded onto S, which is itself where S is F64, or F32 of C's floats. A table
a host writes its doubles in is of the host's set at every version, whatever numbers the program put there first: F64 ⊆ `llvm.double` is true of what is read and not of what is written. One that a header says is of numbers is refused there.

```oro
use go/math
use num
fn root(x ∈ F64) (F64) { case num.of_double(math.Sqrt(x)) { 'some(r) -> r; 'none -> 0.0 } }
```

It is made of two declarations of each target, `finite` and `f64`, the second's `where` the first, and costs one test: a
host's double is held as F64 is. On windows every double comes of an instruction whose rounding is proven, so none is
another set's yet.

### 6.4 The rational of any size

**Two integers** (p, q) with q ≥ 1, the abstraction function p/q, on the IR: a value whose denominator is ∞ is two
values of ℤ, its operations ℤ's, and each integer's representation ρ's as any integer's (ADR 0150). So no target
has anything of its own to provide, and the report and `-words` are ADR 0150's.

| operation | on pairs |
|---|---|
| a ± b | (p_a·q_b ± p_b·q_a, q_a·q_b) |
| a · b | (p_a·p_b, q_a·q_b) |
| a ÷ b, p_b ≠ 0 its obligation | (p_a·q_b, q_a·p_b), both negated where p_b < 0, so q ≥ 1 |
| a < b, a = b | p_a·q_b < p_b·q_a, p_a·q_b = p_b·q_a |
| round(S, a), S's grid G(d) | r_ℤ,m((p_a·d) ÷ q_a) |
| a loop's variable or a join | two, the denominator carried beside the numerator |

A value on a known grid s joins as (m, s). Lowest terms are **not kept**: gcd(p, q) = 1 is a normal form, and no
operation's meaning needs it (equality is the cross product's). The harmonic sum of 1..100 is so held over 100!, 158
digits where its lowest terms have 40. Henrici's algorithms (Knuth vol. 2 §4.5.1) are the optimization, at a
measurement that asks. No fact relates p and q, so a rounding onto a bounded grid is proven only from each one's
interval, and a declared grid is never proven of one: round it. A host's own rational (`big.Rat`) is not used.

## 7. Refusals, each with its reason

- A √ not at the root of a rounding, or two at one root.
- A number returned by an entry point with no declared grid: its numerator alone is another number.
- A ÷ whose divisor is not proven other than 0.
- A transcendental, not built.
- `/` or `%` on a non-integer.
- A rounding onto a set that is not a grid restricted to an interval.
- A rounding's obligation unproven.
- A value held exactly for its size, under `-words`.
- A rounding of a double term no declaration realizes, or onto F64 but to the nearest.
- The host's double, where an operation of the language would read it (§6.3).
- A term of doubles not rounded: an exact interior, step 2.

## 8. Conformance

Each Tier 1 name has a case in `gauntlet/conformance/`, run on Go, the JVM and JavaScript:
- `round` in every mode, on ℤ, a decimal grid and F64, at ties;
- `÷` under a rounding, with negative operands;
- the scope against the per-operation spelling;
- the literal 0.1, exact and rounded;
- `/` on integers, unchanged.

With the sort ℚ (§10):
- 1 ÷ 3 + 1 ÷ 3 + 1 ÷ 3 = 1, folded, and computed from a parameter;
- degrees, minutes and seconds in `fixed(3600, 0..360)`, the operations proven in a word on every target;
- the mean of three cents, exact in `fixed(300, R)`, and rounded to cents in every mode;
- a divisor in 1..12 in a word (lcm 27,720), and one in 1..10⁶ held exactly and reported;
- the harmonic sum of 1..100, exact, and rounded to a grid at each step (two different numbers).

## 9. Step 1: what is built, in order, each with a time limit

1. **This specification** and primitives.md's entries.
2. **Exact numerals** (built 2026-11-01):
   - the core's float literal becomes an exact element of N (`core/num.go`, kind `KDec`), which the
     IR's text carries exactly;
   - a numeral outside F64 at a double is refused, where the reader used to round it.

   The corpus's emission stays byte-identical. The checker's ℤ ≤ N and the internal sort's renaming
   (`f64` to `num`) move to part 3, the first part with a value of N that is not a double.
3. **Decimals** (built 2026-11-01, [decimals-2026-11-01](../../gauntlet/results/decimals-2026-11-01.md)):
   - `round`, `÷` and the modes;
   - `D(k, R)`;
   - ℤ ≤ N in the checker and the IR's literal sorts;
   - the scaled word (§6.1, `ir/numbers.go`), its obligations, and `lib/num`'s `decimal`, over `int.decimal`, at any size (ADR 0235);
   - `examples/num/ledger.oro`, equal to hand-written Go on three targets.

   Found and repaired on the way:
   - the refinement layer's ℤ no longer reasons about numbers (`emit/numnames.go`);
   - a π-parameter on a number is realigned to one scale;
   - a D claim at a call is an obligation;
   - the thresholds are closed under the body's scalings (widening up to).
4. **Doubles** (built 2026-11-01, [doubles-2026-11-01](../../gauntlet/results/doubles-2026-11-01.md)):
   - F64 as the language's set, held as a double, and F64 ∩ [lo, hi] as a separation's normal form;
   - the doubles' interval domain and Theorem A (§5);
   - realization by `ensure` (§6.2), with Go's, the JVM's and JavaScript's declarations, comparisons by
     the Galois connection, and constants folded;
   - the scope;
   - a host's double refused where the language's numbers read it (§6.3);
   - the gauntlet's six float programs in the language's numbers: dot, centroid and search one source
     each, generic, report and smooth one per target for their maps, printing and buffers, at parity.

   Found and repaired on the way:
   - `where len(a) < …` never reached the loop: the integer analysis narrowed a π of the table, not
     the table (interval.go, narrowAssumed);
   - a typing's sort depended on the order it met a value (`numSorts`, a least fixed point);
   - doubles are names of N for the refinement layer, which read `x > 9` over ℤ;
   - `SelectNumbers` did not renumber the values it made, so the printer did not factor through the
     IR's text (ADR 0038).

   **Not built**: `sqrt` and a fused multiply-add,
   which no target declares; the directed modes; F32; a rounding onto F64 of a decimal; `-checked`
   for a rounding.

**Not in step 1**: exact interiors (expansions, the accumulator, step 2), the transcendentals, F(p, …)
other than F64 and F32, D at an entry point's boundary, Q(k, R), stochastic rounding, accuracy claims.

**Planted faults** (each must fail before its rule is trusted; part 4's in `ir/doubles_test.go`, Go's
fusion in `ir/golang`, a false `ensure` by `gauntlet/differential/cases/f64-round.oro`):
- a scaled add whose alignment overflows the word, accepted;
- a `'nearest` tie rounded away;
- a ÷ not at a rounding's root, accepted;
- `round(F64, round(F64, a*b) + c)` realized as a fused operation (`plantFuseFault`);
- Go's `x*y + z` printed without the conversion (`TestGoNeverFusesTwoRoundings`);
- a strict comparison with a constant kept strict against ⌊q⌋ (`plantGaloisFault`);
- a product by more than 1 taken as a link of an accumulator's chain (`plantChainFault`);
- a host's double read by the language's operations (`eval.PlantHostDoubleANumber`);
- a realization whose template computes something else: Go's sum printed as a difference answers
  `0 0 1 1 1 0 0` in the differential case;
- Go's `math.Exp` claimed as `round(F64, exp(x))`: not planted, since a declaration whose `ensure` is
  no ring term realizes nothing (`ringTerm`), and no target declares one;
- a decode letting NaN in: waits for the decode (§6.3).

## 10. The sort ℚ: the order

ADR 0188 item 6, each step with its planted faults, the specification above first (2026-11-29):
1. ~~**The core's numeral a rational in lowest terms**~~ done (2026-11-29) (`core/num.go`), the reader's numerals and the IR's text with
   it, ÷ folded on closed terms; nothing emitted changes. *Planted*: a rational not in lowest terms compared by
   its parts.
2. ~~**÷ at sort N by a constant, by an integer of a small set, and under a rounding**~~ done (2026-11-29), its divisor's obligation, the denominator fact δ in place of σ, the scaled word for
   any s. *Planted*: lcm read as max (1/2 + 1/3 at s = 3), a product's δ as the lcm, the sign of a negative
   constant divisor lost, the divisor's lcm one short.
3. **`fixed(d, R)`** at every claim `D` has, D an abbreviation of it, ~~done~~ (2026-11-29); ~~`num.base` and
   `num.sexagesimal`; YBC 7289's 1;24,51,10 the first program~~ done (2026-11-30, `examples/num/ybc7289.oro`).
4. ~~**The rational of any size**, its report and `-words`, on four targets; then `harmonic`~~ done (2026-11-29).
5. **`float(b, p, emin, emax)`**: ~~inside F64~~ done (2026-12-24, [float](../../gauntlet/results/float-2026-12-24.md)); a decimal format when a program needs one.
