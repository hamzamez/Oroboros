# Integers

**Status, 2026-08-20. Specification. §5 built while writing it; §11 and the rest of §13 are not.**

> **Superseded in part, 2026-09-22, by [ADR 0026](../decisions/0026-an-int-is-an-integer.md).** The
> measurements below stand, and so do the semantics: exact integers, truncating division, the
> dividend's sign. What changed is that ±(2⁵³−1) is no longer the language's `int` on every target.
> It is JavaScript's WORD. Each target declares its own, `(repr (int LO HI) word)`: int64 on Go, the
> JVM and windows, and Go also realizes [0, 2⁶⁴−1] as `uint64`. Legality is per (program, target),
> and the old window survives as W(S) = ⋂ word_T, a number `cmd/portable` reports. Where this
> document says "the portable window" as a language constant, read "the target's word"
> ([word-2026-09-22](../../gauntlet/results/word-2026-09-22.md)). Written before the code that is not yet
written, which is the order [strings.md](strings.md) exists to enforce and the order booleans
followed.

[data-model.md §7](data-model.md) listed eleven questions that must be settled before any integer
is implemented, on the grounds that choosing a representation drags all of them behind it and each
has hosts that disagree. This settles them.

**Everything below is measured on all four targets.** Where the hosts agree, the agreement is a
measurement and not a reading of four specifications — this project has been wrong about that
before ([ADR 0008](../decisions/0008-measurement-over-principle.md)). The x86 column was produced
by our own compiler.

---

## 0a. The operators are the language's now

Everything below was written when `=` was the only integer operator the language
owned and every other one was target-native: `(+ 1 2)` was *"not bound"*, and
each answer here was really an answer about `go.+`. `+ - * / % < <= > >=` are
the language's as of 2026-08-31, found per target the way `=` always was — so
these eleven answers are now the LANGUAGE's guarantees rather than four parallel
host facts.

**One host needed a declaration rather than a rename.** JavaScript's `/` is
float division — `7 / 2` is 3.5 — so `targets/js` declares `idiv` as
`Math.trunc(a / b)` and the language's `/` resolves to it there. `Math.trunc`
and not `| 0`, because the bitwise form coerces to int32 and would silently wrap
every value past 2³¹, well inside the window.

**Reversed by [ADR 0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md)
(2026-10-27, not built):** the bitwise operations are ℤ's own, 2-adic and width-free, and V8's int32
coercion is a lowering cost, not a disagreement of meaning. What follows is the original reasoning.

**Bitwise and shifts are NOT promoted**, and §12's third question is why: V8
coerces both operands to int32 for `& | ^ << >>` (uint32 for `>>>`), so
`(2³²) & -1` is **0** there and 4294967296 on Go, Java and x86. That is an
observable disagreement *inside* the window, which is exactly what makes a
construct Tier 2. Promoting them conditionally, when a declared range fits
int32, is a real design and is not made.

## 0b. The Boolean operations, the shifts and `mod` (ADR 0082)

**Status 2026-11-19: built** on every target's word (bits-2026-10-27) and above it on the host bignums
and K(ℕ*) (bigbits-2026-11-19); not on the fixed limbs.

**Meaning, independently of any target.** Read an integer as its 2-adic expansion, an eventually
constant bit string (bits-research.md §1.5). Then, for all a, b ∈ ℤ:

| J | core | meaning on ℤ | domain |
|---|---|---|---|
| `a & b` | `&` | and, position by position | total |
| `a \| b` | `\|` | or | total |
| `a ⊕ b` (ASCII `\oplus`) | `⊕` | xor, the field 𝔽₂'s addition | total |
| `~a` | `~` | not: `−a − 1` | total |
| `a << k` | `<<` | a · 2ᵏ | k ≥ 0 |
| `a >> k` | `>>` | ⌊a / 2ᵏ⌋ | k ≥ 0, no upper bound |
| `a mod m` | `mod` | the Euclidean remainder, in [0, m) | m > 0 |

Precedence is Go's (j.md §3): `<< >> & mod` with `* / %`, `| ⊕` with `+ -`, prefix `~` with prefix `-`.
`x mod 2ⁿ` is π_n, the residue map; `x & (2ⁿ − 1)` is the same function on every integer.

**Overflow.** Every result is proven in the word, like `+`'s. On a word [−2ᵏ, 2ᵏ) the Boolean
operations cannot leave it (the window is closed under them) and `>>` and `mod` cannot either, so they
are proven at no cost; `<<` is a product and can. JavaScript's word is symmetric, ±(2⁵³−1), and
`~(2⁵³−1)` is −2⁵³, outside it: there the obligation can fail.

**Facts** (`ir/interval.go`, each checked against ℤ by `TestTheBitOperationsAreSound`): for operands in
[−2ᵏ, 2ᵏ), and, or and xor are in [−2ᵏ, 2ᵏ); for non-negative operands, `a & b ≤ min(a, b)`,
`max(a, b) ≤ a | b`, and `a | b`, `a ⊕ b < 2^bitlen(max)`; `~[lo, hi] = [−hi − 1, −lo − 1]`; a shift is
the product or the floor by the shift's power interval; `a mod m ∈ [0, m − 1]`, and `a` itself when
`0 ≤ a < m`.

**Each target realizes them** (each target's `realize` lines, the first where no later one's sets hold the facts, ADR 0088 and 0225; the plain JVM's found by spelling until it is archived):

| | Go | Java / ART | JavaScript | windows (MASM, retired 2026-11-03; LLVM's in `targets/windows/windows.oro`'s `realize`) |
|---|---|---|---|---|
| `&` `\|` `⊕` | `&` `\|` `^` | `&` `\|` `^` | `&` `\|` `^` where the result is proven in S₃₂; with `>>> 0` where it is proven in U₃₂; otherwise, in W, by the split x = h·2³² + l (`and_s53`, `or_s53`, `xor_s53`: (hₓ ∘ h_y)·2³² + (lₓ ∘ l_y), l = ToUint32(x), each step exact below 2⁵³; pairsel-2026-11-21) | `and` `or` `xor` |
| `~` | `^a` | `~a` | `-a - 1` | `not` |
| `<<` | `<<` | `<<` | `a * 2 ** k` | `shl` |
| `>>` | `>>` (a count of 64 or more fills with the sign, as ℤ's floor does) | `a >> Math.min(k, 63)` | `Math.floor(a / 2 ** Math.min(k, 64))` | `sar`, count at most 63 |
| `mod` | `r := a % m; if r < 0 { r += m }` | `Math.floorMod` | `((r) => r < 0 ? r + m : r)(a % m)` | `idiv`, then add m to a negative remainder |

JavaScript's operators compute π₃₂ˢ of the true result for any integer operands, because `ToInt32` is
π₃₂ˢ and the Boolean operations descend to ℤ/2³² (bits-research.md §1.3); so the result's fact, not the
operands', chooses the realization. A program that names a host's own operator (`js.&`, `go.^`) still
gets the host's meaning, as every target-native name does.

**Fusion (ADR 0082 item 3, `ir/fuse.go`).** Under `x mod 2ⁿ`, a term of `+ − · neg & | ⊕ ~` and `<<` by a
constant, each intermediate read only by it, is computed in the target's wrapping operators at its
declared width W (`repr wrap W`: 64 on Go, the JVM and x86, whose plain operators wrap; 32 on
JavaScript, through `Math.imul` and `| 0`), and its intermediates are exempt from the word. Then
`mod 2ⁿ` becomes `& (2ⁿ − 1)` for n ≤ 63, the same function on every integer, and the residue map
`u64-of` for n = 64 on a target with the unsigned word. Division, `%`, `>>`, a comparison, `mod` by a
non-power of two and a call stop it (`TestFusionStopsAtWhatDoesNotDescend`). n > W is computed exactly.

**Above the word (bigbits-2026-11-19, `ir/big.go`).** An operand held exactly makes the operation
exact (`big&`, `big|`, `big⊕`, `big~`, `big<<`, `big>>`, `big-mod`), a shift's count staying a word; its result is held exactly unless its fact is inside S, where it
comes back by r (`big-word`): `y & 1` is in [0, 1] and `x mod m`, m a word, in [0, m). Go's `math/big`
(And, Or, Xor, Not, Lsh, Rsh, Mod), JavaScript's BigInt and Java's BigInteger compute ℤ's 2-adic
functions on a sign and magnitude. K(ℕ*) derives them from operations on naturals, a negative a being
~(A − 1) and A − 1 the magnitude of a + 1 (`emit/natnum.oro`'s bits): a & b is A & B, A & ~B′ or
−((A′ | B′) + 1) by the signs, and or and xor likewise by De Morgan; a·2ᵏ is a product by 2^(k mod d)
and k div d zero digits; ⌊A/2ᵏ⌋ a product by 2^(d − k mod d) and digits dropped, and ⌊−A/2ᵏ⌋ =
−((A′ >> k) + 1). The fixed limbs have none yet (refused, `ErrNoLimbForm`).

**A host type under a second reading (ADR 0083).** A representation is a host type and an
abstraction function. Where the function is not the host's own, the target states it:
`repr 0..255 host "byte" read "(${x} & 0xFF)" write "(byte) ${x}"` on the JVM, whose `byte` is
signed. A table element so held is read through `read` and stored through `write`, and the move is
the identity on ℤ, so no answer changes; a file's bytes are then the host's own `byte[]`, uncopied.

**The unsigned word as a pair (ADR 0083, `ir/pairs.go`).** A target whose word is narrower than 64 bits
declares `repr 0..2^64-1 pair` (JavaScript): U is held as two digits base 2³², hi·2³² + lo, and every
value there, and every operation fused under `mod 2ⁿ` with 32 < n ≤ 64, is expanded into the digits' own
operations, which the decision then proves inside the word (pairs-2026-10-28).

## 0c. The power (ADR 0185)

`x ^ n` for x ∈ ℤ and n ∈ ℕ is the monoid homomorphism n ↦ xⁿ of (ℕ, +, 0) into (ℤ, ·, 1):
x⁰ = 1 (0⁰ included) and x^(m + n) = x^m · x^n. It owes `n >= 0`, a `where` the language declares
on every target; no target declares `^` (its own `^` is the host's XOR, the language's `⊕`).

- **Folded** where both operands are closed, exactly at any size (ADR 0156), but past 2²⁰ bits
  for |x| ≥ 2, which is left to the program.
- **Decided** as one operation: for x ∈ [a, b] and n ∈ [c, d], the hull over k ∈ {c, c + 1,
  d − 1, d} of xᵏ's image, which is monotone in x for odd k and the square's shape for even k
  (|x|ᵏ is monotone in k for |x| ≥ 1, and 0ᵏ ∈ {0, 1}); exact on integer boxes.
- **Computed** by its definition, square-and-multiply over n's binary digits, expanded on the IR
  after the decision (`ir/pow.go`), on every target. Every product is x^k with k ≤ n, so
  |x^k| ≤ max(1, |xⁿ|) = M (**the lemma**): each product carries [−M, M], read off the
  decision's fact for xⁿ. In the word the products are words; past it they are held exactly, their
  size bounded; in U past S the bound is not carried, and the products are what the decision makes
  them. Under `-checked` a product leaving the word traps, and by the lemma's contrapositive xⁿ
  leaves it too, so no trap is spurious. The loop takes 63 digits where n < 2⁶³ is proven.

## 0. What does not change

[ADR 0012](../decisions/0012-portable-integer-range.md) stands, and this specification is mostly
its consequences worked out:

> An `int` is a mathematical integer. Arithmetic on it is exact. The portable range is
> −(2⁵³−1) … 2⁵³−1. Outside that range the behaviour is the target's, differs between targets, and
> carries no portability claim.

The window is JavaScript's, and §7 shows it pays for itself somewhere unexpected.

## 1. Representation

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| | `int` (64-bit) | `number` (binary64) | `long` | `qword` |

**Decision: the target's machine word, and no second representation.** A bignum is a separate
decision with its own ADR, and this specification is deliberately writable without it.

**Why not decide the bignum now.** Because its price is a 3× spread —
[overflow-2026-08-19](../../gauntlet/results/overflow-2026-08-19.md) measured the fixnum check at
1.31× on Java, ~1× on x86, 2.61× on Go and 3.74× on JavaScript — and
[data-model.md §0](data-model.md) says a name whose price differs by that much across targets does
not mean the same thing on all of them. Deciding it needs the *product* type first, because a
usable bignum keeps its small case inline in the value, and `math/big` without one is 38.9× even
used perfectly.

## 1a. A declared set is a claim, and the facts choose the representation

**Built 2026-10-26** ([ADR 0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md),
[claimset-2026-10-26](../../gauntlet/results/claimset-2026-10-26.md)). The bignum §1 deferred is
ADR 0019's rung above the word, chosen on the IR (ADR 0034, 0035). What decides it:

- **ρ(v) is ρ of v's proven fact**: the signed word inside S, the unsigned inside U (ADR 0033), the rung
  above past both. A declared set, `n ∈ Nat` or a result `(0..2^100)`, is a claim: an obligation on an
  argument (ADR 0028), a claim decided at the definition (ADR 0072), enforced at run time above the
  word where unproven (ADR 0029). It names no representation.
- **The consent is a claim's demand**: an operation not proven inside the word is refused (ADR 0019
  item 2) unless a claim above the word on its path demands the value, and then it is computed exactly
  if and only if its fact leaves the word.
- **Supply is where the claim is the fact**: an entry point's parameter, which the host passes and
  nothing proves smaller; a host result declared `big`; a constant outside S; and a definition's
  parameter when the definition is checked alone at its claim (ADR 0072). Inlined, a definition's
  parameter is its argument's fact.
- **A result that claims nothing** (ADR 0062 item 8) is held as its yields are: exactly when one is.
- **`Int` is ℤ at an entry point too** (ADR 0147, built 2026-11-21): an export's `Int` parameter is
  ρ of its set and its `where`'s bounds (by constants, by a table's length, and through another
  parameter), the word where they bound it inside the word and otherwise the host's integer of any
  size; windows, whose callers are C's, refuses an unbounded one. A result declared `Int` demands
  each yield whose own fact leaves S, so it is held as its values are. **The consent** above is then
  any consumer whose set is ℤ: `Int`, a range above the word, `decimal`, which prints. A map's value
  is a word by storage; a table's element is held as §1d says.
- **A value held above the word comes back into it where its fact is inside the word** (ADR 0079
  item 4; built 2026-11-15, [chapters56-2026-11-15](../../gauntlet/results/chapters56-2026-11-15.md)):
  at a word position, a value whose proven fact is in S is r(v), `big-word`, the retraction ℤ ⇀ S that
  is the inclusion `big-of`'s partial inverse, so r ∘ ι = id_S and r is the identity on every value
  the decision lets reach it. It is not the silent narrowing [unbounded-rung.md](../unbounded-rung.md)
  §3 refuses: that one is applied without a proof and loses a value; this one is applied only with
  one and loses nothing. Each host's is exact on S (`Int64()`, `Number`, `longValue()`; K(ℕ\*)'s
  `word` reads its first digit and its sign). A value whose fact leaves the word is refused as
  before. From fixed limbs it is refused by name, owed.

| | ρ |
|---|---|
| `fn inc(n ∈ Nat) (Nat) { n + 1 }` used in `f(x ∈ 0..100) (0..200)` | the word: `func GenF(v0 int) int` |
| `export fn e(n ∈ Nat) (Nat) { inc(n) }` | the host's bignum: `func GenE(v0 *big.Int) *big.Int` |
| `fn grow(n ∈ Nat) (Nat) { n * n }` used on `x ∈ 0..2^40` | exact, consented by grow's claim |
| `export fn h(x ∈ 0..2^40) { x * x }` | refused: no claim above the word |
| `export fn h(x ∈ 0..2^40) (Int) { x * x }` | exact: a result in ℤ, `func GenH(v0 int) *big.Int` |
| `export fn s(n ∈ Int) (Int) { n * n }` | the host's bignum: `func GenS(v0 *big.Int) *big.Int` (ADR 0147) |

## 1b. Above the word on fixed limbs: magnitudes, and the group completion over them

On a target with no bignum, a value held exactly is held in **fixed limbs** (ADR 0019, 0035): V_n,
n limbs of 24 bits, d(t) = Σ_{i<n} tᵢ·2²⁴ⁱ, which realizes N_k = [0, 2ᵏ) for k ≤ 24n. A signed set
Z_k = (−2ᵏ, 2ᵏ) is realized by **Z(V_n)**, the group completion of the magnitudes in its sign-magnitude
normal form (ADR 0098): a table of n + 1 entries, the magnitude in [0, n) and the sign in entry n, 0 or
1, with sign 0 when the magnitude is 0.

| ℤ | on Z(V_n) |
|---|---|
| a + b, equal signs | that sign, \|a\| + \|b\| |
| a + b, different signs | the larger magnitude's sign, the larger minus the smaller |
| a − b | a + (−b) |
| a · b | the product of the signs, \|a\| · \|b\| |
| a / k, a % k, k a word in [0, 2²⁸) | the magnitudes' quotient and remainder, the dividend's sign on both (truncated); a negative k is a · k's sign on the quotient, not built (signlimbs-2026-11-09) |
| a < b | by sign, then by magnitude, reversed when both are negative |
| render(a) | "−" when negative, then the magnitude's numeral |

The bound |x| < 2ᵏ is the magnitude's, so Z_k's enforcement is N_k's on the magnitude (ADR 0029).
A target with a bignum takes it for a signed program instead.

## 1c. ℤ on a target with no bignum: numerals of any length (ADR 0099)

A set with no bound has no representation of finite carrier (integers-research Proposition 1). So on
a target with no bignum, a value held exactly whose set is unbounded is held in **K(ℕ\*)**, the group
completion over the positional numerals in base B = 2^w, w the triple's native word (ADR 0124: 2⁶⁴
on x86_64, ADR 0106; 2³² on i686; 2⁶³ under ADR 0104, 2³² before), a digit a natural of the
unsigned word and every step u·v + w + k ≤ B² − 1 the native double word's, read unsigned (ADR
0105):
- **a value is one table t**, digit i at t[i] for i < len t − 1;
- **its last entry is the signed size h = ±m**, where m is 1 + the index of the top nonzero digit, or 0;
- every slot from m to len t − 2 holds 0;
- d(t) = sgn(h) · Σ_{i < len t − 1} t[i]·Bⁱ, and zero is h = 0, its one representative.

len t is a capacity, computed by each operation from its operands' sizes. Every operation builds its
result by writing [0, len t) at its counter, the header last, so a result is born full (ADR 0097).

| ℤ | on K(ℕ\*) | capacity |
|---|---|---|
| a ± b | one recurrence x + σ·y, carries in {−1, 0, 1}, σ and the order chosen by the signs and \|a\| against \|b\| (Knuth's A and S) | max(m_a, m_b) + 2 |
| a · b | schoolbook rows into a zero table, uᵢ·vⱼ + w + k ≤ B² − 1 in U₆₄ (Knuth's M) | m_a + m_b + 1 |
| a · k, k a word in [0, 2²⁸) | one pass | m_a + 2 |
| a / k, a % k, k a word in [1, 2²⁸) | one pass from the top, the dividend's sign; the quotient's size m_a or m_a − 1 by a's top digit against k | m_a + 1 |
| a / b, a % b, b above the word | Knuth's D: the Mealy machine of long division over the digits from the top, q̂ by Theorem B and D3, at most two add-backs a step | m_a − m_b + 2 |
| a < b | by sign, then size, then digits from the top | |
| render(a) | \|a\| divided by 10⁹, nine digits per division, the quotient carried; the numeral found on the frozen field and copied once | a field of 10·len a + 9 |

ℤ has no bound, and the finite end of an unbounded set, such as `Nat`'s 0, lies inside the word,
where ADR 0087 decides it at the definition. What is checked at run time is the machine's: a numeral
is held while its table fits, len t ≤ max_len, and a capacity past it is a crash, never a numeral cut
short. A bounded set keeps the fixed limbs (§1b), and moves to K(ℕ\*) whole when it uses an operation
they lack, its set enforced by sign and bit length (ADR 0029). `decimal`'s argument is demanded on every target,
since render is ℤ's; a word value still renders in the word where the target has no bignum.

## 1d. A table's element (ADR 0189)

**ρ([0, n) → S) = [0, n) → ρ(S)**: a table is held as ρ holds one element, position by position. The
tables that flow into one another are one **class** and have one representation (Theorem D′), the least
on the target's ladder that holds everything stored there. A class's element ε is a node of the rung's
fixed points: a store, a literal's entry and a rule's value join into it, and it joins into each read.

| ε's hull | held as |
|---|---|
| in a declared narrow carrier | that carrier (Go's `byte`, `int16`, …; the LLVM layer's `i8`, `i16`, `i32`, signed and unsigned) |
| in S, or in U where the target has it | the word |
| in E, where every read is one E computes | the double word: two digits a position, one region of 2n words, [0, n) → (W × W) curried (Go `[]uint64`, the JVM `long[]`); LLVM's `i128` |
| past that, on a target with a bignum | the host's integers, `[]*big.Int`, `BigInteger[]`, an `Array` of BigInt, reported, and refused by `-words` |
| past that, on a target with none | refused by name (a table inside a table is not built) |

- **A class is free unless something fixes it**: an export's parameter, a result declared with a set of
  its own, a host's parameter or result, a callback's table, a struct's field, a kept definition's
  parameter, a comparison of two tables. A fixed class is a sink, as it was.
- **A result declared `Array(Int)`** is ρ of its proven elements (ADR 0147's rule for one integer): the
  host's words where the proof puts them there, its integers of any size where it does not. A host has no
  table of double words, so E is never a boundary's.
- **A parameter `Array(Int)` of an export** is the host's integers of any size (`[]*big.Int`,
  `BigInteger[]`, an `Array` of BigInt), as `Int` is; windows, whose callers are C's, refuses it by name.
  Words are said, `Array(-2^63..2^63-1)`, a module's `Word`, or a narrower range.
- **A definition's `Array(Int)` is any table of integers**, so what it claims is decided with its elements
  ⊤ (ADR 0072), whatever each call holds them in.
- **A fresh table is full of the zero of ℤ** (tables.md §14.3), so a table of the host's integers is
  filled with one object that is zero, Go's and the JVM's fresh arrays holding nil. An element is never
  written in place: an object a table holds is owned by no loop variable (`ir/bigreuse.go`).
- **On JavaScript a value of U is a pair and a table holds none**, so what is stored past S is in ℤ.
- **A scope's value is a join** of the rung, as an `if`'s is.

## 2. Overflow

**Decision: outside the window there is no portable meaning, and the compiler can be asked to say
so at run time.**

- **By default**, the behaviour is the target's — wrapping on Go, Java and x86, silent precision
  loss on JavaScript. That is ADR 0012 unchanged.
- **`-checked`** rewrites every operation the compiler cannot prove stays in the window to the
  target's declared checked form, which **traps**
  ([selection-2026-08-19](../../gauntlet/results/selection-2026-08-19.md)). **Every counted
  operation is then proven, trapped, or closed on the word, or the program is refused**, naming the
  operations the target has no checked form for (`ir.CheckedRefusal`;
  [checked-2026-11-18](../../gauntlet/results/checked-2026-11-18.md), the book's finding 93).
  - **Lemma C (closed on the word).** By induction, when every counted operation is proven or
    trapped, every value held in the word W is in W at run time. So an operation mapping Wⁿ into W
    needs no trap: on a two's-complement word, `~`, `&`, `|`, `⊕`, `>>` and `mod`; on JavaScript's
    symmetric ±(2⁵³−1), negation, `/`, `>>` and `mod`, but not the Boolean operations
    (−(2⁵³−1) & −2 = −2⁵³). Such an operation is counted apart, closed and not proven.
  - **The checked forms**: Go and the JVM check `+ − × /` and `<<` (and the JVM a host's `neg`);
    JavaScript checks `+ − ×`, `<<` and `~` by its own result, since for safe integers a, b,
    fl(a ∘ b) is safe iff a ∘ b is, and then exact (Lemma S, in `targets/js/builtin.oro`); the LLVM
    layer by its overflow intrinsics.

The compiler can prove a great deal: **100% of integer operations in the corpus once one range is
declared, 54% with nothing declared**
([sct-2026-08-19](../../gauntlet/results/sct-2026-08-19.md)).

**Why not trap by default.** Three reasons, and the first is decisive.
[checkcost-2026-08-19](../../gauntlet/results/checkcost-2026-08-19.md) measures the cost at
**1.23× to 4.54×**, and a 4.54× regression for a program that asked for nothing breaches
requirement 5. Second, when this was decided **JavaScript declared no checked form**, so trapping
by default would have made the same program trap on three targets and go silently wrong on the
fourth (it declares them since checked-2026-11-18). Third, it reverses a written ADR, and doing that accidentally is what
[assessment-2026-08-20 §2](../assessment-2026-08-20.md) exists to record.

**Why not promote to a bignum.** §1.

## 3. Division: rounding

Measured, `-7 / 2` and `7 / -2`:

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `-7 / 2` | −3 | −3 | −3 | **−3** |
| `7 / -2` | −3 | −3 | −3 | **−3** |

**Decision: truncation toward zero.** All four hosts agree, so this costs nothing anywhere.

**Why not floor division**, which Python, Haskell's `div` and mathematics generally prefer, and
which has the better property that the remainder is always non-negative? Because **no target does
it**, so every division would need a correction — a comparison and an adjust — on all four hosts, to
buy a convention that only matters for negative operands. Knuth prefers floored division in TAOCP
and he is arguing about mathematics; we are arguing about four instruction sets that all made the
other choice.

If a program wants floored division it is four lines and it says so.

## 4. Division: the sign of the remainder

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `-7 % 2` | −1 | −1 | −1 | **−1** |
| `7 % -2` | 1 | 1 | 1 | **1** |

**Decision: the remainder takes the sign of the dividend**, which is what truncation forces, and
the identity holds on every target:

```
(a / b) * b + a % b  ==  a
```

Verified on Go, Java and x86. It is the same choice as C99, Java, Go and every mainstream
instruction set, and it is not independent of §3 — pick truncation and this follows.

## 4a. The quotient at the word's corner (plan item 8, quotient-2026-11-03)

**Theorem.** For b ≠ 0, |a / b| ≤ |a|, with equality iff |b| = 1; and |a % b| < |b|. *Proof*:
|a / b| = ⌊|a| / |b|⌋ under truncation, and |a| / |b| ≤ |a| with equality iff |b| = 1; the remainder
is a − b·(a / b), of the dividend's sign and smaller than |b| (§4). ∎

So on a word [−2ⁿ⁻¹, 2ⁿ⁻¹ − 1] a quotient leaves it at exactly one point, −2ⁿ⁻¹ / −1 = 2ⁿ⁻¹, and a
remainder never does. On a symmetric word (JavaScript's ±(2⁵³ − 1)) neither leaves it.

| −2⁶³ by −1 | Go | Java | x86-64 | LLVM |
|---|---|---|---|---|
| `/` (ℤ: 2⁶³) | −2⁶³ | −2⁶³ | #DE | `sdiv` undefined |
| `%` (ℤ: 0) | 0 | 0 | **#DE** | `srem` undefined |

**Decision: `/` is decided like `+`** (§2, ADR 0019): the quotient's interval is computed exactly and
the operation is refused unless it is proven inside the word, or trapped under `-checked` by the
target's checked form. The transfer is exact by monotonicity: on a region where b keeps its sign,
truncating division is monotone in each argument, so its extremes are at the region's corners, and a
divisor straddling 0 is two regions, [lo, −1] and [1, hi] (b ≠ 0 is §5's obligation). A quotient is
refused exactly when the facts allow a = −2⁶³ and b = −1. **`%` is not counted**, since it cannot
leave the word; a target whose instruction is undefined or traps at the corner realizes it with −1
as its own arm (a % −1 = 0), as windows' `lang.rem` does (and MASM's `irem` did, until it retired).

The checked forms: Go's tests `b == −1 && a != 0 && a == −a` (−2⁶³ is the one nonzero x with
x = −x in two's complement), the JVM's `Math.negateExact` at −1 (JDK 18's `Math.divideExact`,
written for 17), and LLVM's arm at −1 is `0 − a` by `ssub.with.overflow`, a trap when it overflows
(on MASM, until it retired, x86's `idiv` was its own: it raises #DE at the corner and nowhere else).

## 5. Division by zero

**This is the sharpest divergence in the whole numeric story, and it does not go away.**

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `1 / 0` | panic | **`Infinity`** | `ArithmeticException` | #DE, process dies |
| `1 % 0` | panic | **`NaN`** | `ArithmeticException` | #DE |

Three targets stop the program. JavaScript **produces a number and keeps going**, and that number
is not an integer.

**Decision: a zero divisor is a precondition, not a behaviour.**

```lisp
(prim / ((a int) (b int)) int expr "%s / %s" pure (where (!= b 0)))
```

An undischarged obligation is **reported, never assumed** — the rule
[refinements.md](refinements.md) already runs on. That means a program dividing by a variable gets
a diagnostic until it proves the divisor non-zero, exactly as one indexing an array does.

**Why not specify a value.** Because to specify one is to emulate it: JavaScript would need a
branch on every division to trap, and the other three would need a branch to produce `Infinity` —
which is not even representable in an `int`. Both directions pay everywhere for a case no correct
program has.

**Why not leave it undefined.** Because it is *checkable*, and the machinery to check it exists.
`d ≠ 0` is a **disjunction** — `d < 0 ∨ d > 0` — and the fragment in `emit/linear.go` is
conjunctions of linear inequalities. It is discharged by **case split**: prove either disjunct
([types-direction.md §6.7](../types-direction.md)). That is cheap and complete for this shape.

**And the JavaScript hazard is named rather than hidden.** On that target a division by zero is
silently wrong, and no check we can afford will find it. A program that divides by a value it has
not bounded is not portable to JavaScript, and covering should eventually say so.

## 5a. Negative zero, which is the divergence that was actually live

§5's hazard turned out to be closed. This one was not, and it arrived with the fix for a different
problem — JavaScript's `/` being float division, so the language's `/` lowers to `Math.trunc(a / b)`
there.

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `-1 / 2` | `0` | **`-0`** | `0` | `0` |
| `-2 % 2` | `0` | **`-0`** | `0` | `0` |

Wherever the true result is zero and the dividend is negative, V8 yields negative zero — from
`Math.trunc` and from `%` alike.

**It hides almost everywhere**, which is what makes it dangerous rather than merely untidy:
`-0 === 0` is true, `String(-0)` is `"0"`, and every arithmetic operation normalises it, so
`-0 + 5` is `5`. The one thing that shows it is printing the value unmodified, where `console.log`
gives `-0`. **The same program printed `0` on three targets and `-0` on one.**

**Decision: normalise at the target, with `+ 0`.** `targets/js` declares

```lisp
(prim idiv ((a any) (b any)) any expr "(Math.trunc(%s / %s) + 0)" pure (where (!= b 0)))
(prim irem ((a any) (b any)) any expr "((%s %% %s) + 0)"          pure (where (!= b 0)))
```

`+ 0` maps `-0` to `0` and is the identity on every other value, negatives included — `-1 + 0` is
`-1`. One addition, no branch, and it is exact for every integer in the window.

The host's own `js./` and `js.%` are left alone: a program that names them has chosen JavaScript and
should get JavaScript. It is the LANGUAGE's `/` and `%` that must agree on four hosts.

**The differential case has to print the value raw**, and that is the part worth keeping: a case
that folded the quotient into a larger answer would pass with the bug present, because the addition
would normalise the sign away. `gauntlet/differential/cases/negative-zero.oro` returns the division
itself, and it fails with the `+ 0` removed.

## 6. Comparing an `int` with an `f64`

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `1 == 1.0` | does not compile | **`true`** | does not compile (needs a cast) | different registers |

**Decision: refused. There is no mixed comparison and no implicit conversion.**

The checker already enforces it — `int` and `f64` are distinct type names and `(== 1 1.0)` is a
type error — and this specification is confirming that rather than changing it.

**Why not allow it, since JavaScript does?** Because JavaScript is the *only* target that can, and
allowing it would mean a portable name whose meaning on three of four targets is "will not compile".
That is not a portability claim, it is a compile error waiting for a change of target.

**Why not insert a conversion.** Because the conversion is §7 or §8, and §8 has a precondition. An
implicit conversion would hide a precondition, which is the one thing
[data-model.md §0](data-model.md) forbids.

## 7. `int` → `f64`

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `2⁵³−1` round-trips exactly | **yes** | **yes** | **yes** | yes |

**Decision: total and exact for every portable `int`. It needs no precondition.**

This is the window paying for itself somewhere nobody chose it for. 2⁵³ is where a binary64 stops
representing consecutive integers, and the portable range was set to JavaScript's number type —
so **the range of a portable `int` is exactly the range in which `int → f64` is lossless.** The
constraint that looked like a concession to the weakest host turns out to make the one conversion
everybody needs free and total on all four.

## 8. `f64` → `int`

Measured, and this is where the hosts fall apart:

| | Go | JavaScript | Java | x86-64 |
|---|---|---|---|---|
| `1.9` | 1 | 1 | 1 | 1 |
| `-1.9` | −1 | −1 | −1 | −1 |
| `NaN` | **−9223372036854775808** | **`NaN`** | **0** | 0x8000…0 |
| `1e300` | **−9223372036854775808** | **`1e300`** | **9223372036854775807** | 0x8000…0 |

Three hosts, three answers, and JavaScript does not return an integer at all.

**Decision: truncation toward zero, with a precondition that the value is finite and inside the
window.**

```lisp
(prim int-of-f64 ((x f64)) int expr "int64(%s)" pure
  (where (and (<= -9007199254740991.0 x) (<= x 9007199254740991.0))))
```

In the domain, all four agree exactly. Outside it, they disagree three ways and the specification
claims nothing.

**Why not clamp**, as Java does? Because Go and x86 do not, so clamping costs two comparisons and a
select on the two targets that are fastest at everything else — to make a wrong answer uniform
rather than to prevent one.

**Why not define NaN as zero**, as Java does? Same reason, and worse: it makes a *type error*
silently produce a plausible number.

## 9. Equality

**Decision:**

- On `int`, equality is mathematical equality. All four hosts agree inside the window; outside it
  the values are not portable anyway (§2).
- On `f64`, equality is **IEEE-754** — because every host's `==` is. So `NaN == NaN` is false, float
  equality is not reflexive and not an equivalence relation, and any refinement mentioning it falls
  outside the decidable fragment: an opaque atom, matched by name or refused (refinements.md §3a). That is already recorded in
  [ADR 0012](../decisions/0012-portable-integer-range.md) and is restated here because it is a
  consequence people forget.
- **Never between the two** (§6).

## 10. Ordering

**Decision: `int` is totally ordered; `f64` is not.**

IEEE-754 comparison is a partial order — `NaN` is unordered with everything including itself, so
exactly one of `a < b`, `a == b`, `a > b` is *not* guaranteed to hold. Every host is like this and
nothing can be done about it cheaply.

The practical consequence, and the reason this is worth writing down: **a sort or a `min`/`max`
over `f64` has no portable meaning in the presence of NaN**, and any such library must say what it
does. On `int` there is no such problem and none of this applies.

## 11. Constant folding

**Superseded by [ADR 0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md)** (intconst-2026-11-22): an
integer constant is an element of ℤ, folded exactly at every size, a value past the word its numeral,
not left alone outside the window as below. The section is kept as the specification first built (stale line corrected 2026-11-24, not-built.md §6).

**Decision: fold when every operand is a literal AND the result is inside the window. Otherwise
leave the term alone.**

The condition is what makes it sound, and it is exactly
[ADR 0009](../decisions/0009-staging-preserves-results.md)'s rule applied to integers:

> Staging must not change an answer.

Inside the window, arbitrary-precision arithmetic and every target's machine arithmetic agree
exactly — that is what the window *means*. Outside it they do not: folding `2⁶² + 2⁶²` at arbitrary
precision gives 2⁶³ where an `int64` wraps, which is `0.1 + 0.2` in integer clothing and is the bug
ADR 0009 exists to prevent.

**The target must declare which primitive is which operation.** The language has no arithmetic;
`go.+` means *Go's* `+`, and only the target knows that. So folding is opt-in per primitive, the
way `checked` is:

```lisp
(prim + (int int) int expr "%s + %s" pure (fold add) (checked add-exact))
```

**Why not fold by name.** `emit/linear.go` already maps `+` → `add` for the decision procedure, and
that is a heuristic which is fine for an *analysis* — being wrong makes it prove less. Folding is
not an analysis; being wrong changes the answer. A heuristic must not be load-bearing for
correctness.

**Why bother.** Because it is visible in emitted code today. A three-layer byte-accessor library
fuses to one expression and leaves this behind:

```go
var i int = (0 + 2)
return (((((b[0]) << 8) | (b[(0 + 1)])) << 16) | (((b[i]) << 8) | (b[(i + 1)])))
```

Go's compiler folds `0 + 1`; the windows target has nothing that will. And the unfolded `(0 + 2)`
is not *duplicable*, so call-by-need bound it to a name — a `let` that exists only because a
constant was not a constant.

**And it does not contradict "no primitive is ever evaluated"** as much as it looks. That rule
([state.md §3](state.md)) is about the *language* not knowing arithmetic, and it still will not:
folding happens only where a target has declared what its primitive means, which is the same
mechanism as every other thing a target declares.

---

## 12. The three questions

[state.md §6](state.md) demands these of every addition.

**1. What does it mean, independently of any target?** An `int` is a mathematical integer.
Arithmetic is exact within ±(2⁵³−1). Division truncates toward zero and the remainder takes the
dividend's sign. `int → f64` is exact; `f64 → int` truncates within a precondition. Equality and
ordering on `int` are mathematical and total; on `f64` they are IEEE's.

**2. What does each target do with it, and do they agree?** Measured throughout. They agree on
everything in the window: arithmetic, division rounding, remainder sign, `int → f64`, and
truncation of an in-domain float.

**3. If they disagree, is the disagreement observable?** Yes, in exactly three places, and each is
handled by refusing to claim rather than by emulating:

| | handled by |
|---|---|
| outside the window | no portable claim; `-checked` reports it at run time (§2) |
| division by zero | a precondition, and a named JavaScript hazard (§5) |
| `f64 → int` out of domain | a precondition (§8) |

Strings passed this test "only by having almost no operations". Integers pass it by having a
**window**, and by turning the three edges into obligations the compiler can check.

## 13. What this specification asks to be built

In order, and none of it is a language change:

1. ~~**The `!=` discharge**~~ — **built**. A disequality is a two-case split against the fragment
   that already existed. Writing it found two further gaps, both of which had been silently costing
   the checker everything on the native targets: **a plain `if` did not assume its guard at all**
   (only a loop's clause chain did), and **`negate` did not resolve a target's own spelling**, so
   `go.<` negated to nothing and the second half of Hoare logic never fired where programs live.
2. ~~**`(where …)` on division**~~ — **built**, on all four native targets. `(if (== b 0) 0 (/ a b))`
   discharges; `(/ a b)` with nothing known is refused. **`f64 → int` is not yet declared.**
3. ~~**`(fold OP)`**, per §11~~ — **built**, and it needed the operators to be
   the LANGUAGE's first. Folding `go.+` would have meant assuming one host's
   semantics; `+` has semantics this document verified on all four. **A fold
   is an equation of ℤ at every size** (ADR 0156, 2026-11-22): a result past
   the word is the integer it is, written as its numeral past `int64`, since
   every target computes ℤ (ADR 0026, 0150); the window this item once kept,
   ADR 0009's, held the compiler's carrier for the language's meaning.
   Division by zero is **not** folded: it is a precondition, so the decision
   refuses it with the call site rather than the compiler panicking.
4. ~~**Covering for the JavaScript division hazard**~~ — **already closed, and more strongly than
   this asked for.** It wanted a program dividing by an unbounded value to be *told it is not
   portable* on JavaScript. What actually happens is that the program is **refused on every
   target**, because the precondition is discharged at the call site and an unproven one is an
   error rather than a note. Verified across the boundary:

   | what is known about `n` in `(/ a n)` | |
   |---|---|
   | nothing | **refused** — *"`/` requires `(!= n 0)`, which does not follow"* |
   | `(where (<= 0 n))` | **refused** — `n` may still be 0, which is the right answer |
   | `(where (< 0 n))` | accepted |
   | `(where (!= n 0))` | accepted |
   | `(if (= n 0) 0 (/ a n))` | accepted — the guard discharges it |

   So `1 / 0` cannot reach a backend, and JavaScript's `Infinity` is unreachable rather than
   merely reported. Portability does not need computing here because the divergent state is one
   the program has already been refused for being able to enter.

5. ~~**Negative zero on JavaScript**~~ — **found and closed 2026-08-31**, §5a.

What it does **not** ask for: a bignum, a second integer type, fixed-width types, or any change to
the reader, the reducer, or the term language.
