# Integers

Status: built, but for what §13 names. Decided by [ADR 0026](../decisions/0026-an-int-is-an-integer.md) (an integer is an integer),
[0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md) and
[0150](../decisions/0150-a-set-is-a-claim-and-rho-alone-chooses.md) (a set is a claim, the facts choose how a value is held),
[0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md) (the bits),
[0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md) (constants) and
[0185](../decisions/0185-the-power-is-the-monoid-homomorphism-of-n-into-z.md) (the power). Rewritten in J 2026-12-12, section numbers kept; the document
in the notation J replaced, written when the language's integer was ±(2⁵³−1) on every target, is in git at 5982cfeb with its measurements of the hosts. A
block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
export fn mean(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-2^63..2^63-1) { (a + b) / 2 }

export fn factorial(n ∈ 0..1000) (Int) {
    loop i = 1, p = 1 { i > n -> p; else -> again(i + 1, p * i) }
}
```

Both are right for every argument: the sum in `mean` may leave the machine's word and is held in two, and the product in `factorial` is as long as
it is.

---

## 0. What an integer is

An element of ℤ, and an operation on integers is ℤ's. No program of the language sees a width: how a value is held, the host's word, its unsigned word, two
words, or the host's integers of any size, is chosen by what is proven of it (§1a), and the choice changes no answer. A program asks for the machine's
wrapping by its name, `mod 2^64` (§0b).

## 0a. The operators

| J | on ℤ | defined where |
|---|---|---|
| `a + b`, `a - b`, `a * b`, `-a` | ℤ's | everywhere |
| `a / b` | the quotient, rounded toward 0 (§3) | b ≠ 0 |
| `a % b` | a − b · (a / b), of a's sign (§4) | b ≠ 0 |
| `a mod m` | the remainder in [0, m) | m > 0 |
| `a ^ n` | the power (§0c) | n ≥ 0 |
| `a & b`, `a \| b`, `a ⊕ b`, `~a`, `a << k`, `a >> k` | ℤ's bits (§0b) | k ≥ 0 |
| `==`, `!=`, `<`, `<=`, `>`, `>=` | ℤ's order | everywhere |

They are the language's, on every target; each target says which of its own operations computes each, and where
([ADR 0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md)). What an operation is defined on is an obligation,
proven where it is written ([claims.md](claims.md)).

## 0b. The Boolean operations, the shifts and `mod` (ADR 0082)

Built on every target's word and above it, but on the fixed limbs.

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

| | Go | Java / ART | JavaScript | windows, LLVM's |
|---|---|---|---|---|
| `&` `\|` `⊕` | `&` `\|` `^` | `&` `\|` `^` | `&` `\|` `^` where the result is proven in S₃₂; with `>>> 0` where it is proven in U₃₂; otherwise, in W, by the split x = h·2³² + l (`and_s53`, `or_s53`, `xor_s53`: (hₓ ∘ h_y)·2³² + (lₓ ∘ l_y), l = ToUint32(x), each step exact below 2⁵³; pairsel-2026-11-21) | `and` `or` `xor` |
| `~` | `^a` | `~a` | `-a - 1` | `xor` with −1 |
| `<<` | `<<` | `<<` | `a * 2 ** k` | `shl` |
| `>>` | `>>` (a count of 64 or more fills with the sign, as ℤ's floor does) | `a >> Math.min(k, 63)` | `Math.floor(a / 2 ** Math.min(k, 64))` | `ashr`, count at most 63 |
| `mod` | `r := a % m; if r < 0 { r += m }` | `Math.floorMod` | `((r) => r < 0 ? r + m : r)(a % m)` | `srem`, then add m to a negative remainder |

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

- **A negative exponent** is 1 ÷ x⁻ⁿ, a number of ℚ, where both operands are closed and x ≠ 0 ([ADR 0332](../decisions/0332-a-negative-power-is-its-number.md)): `2^-3` is `0.125`.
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

## 1. How a value is held

| set | Go | the browser | the JVM | windows |
|---|---|---|---|---|
| S, the word | `int`, 64 bits | a number, ±(2⁵³ − 1) | `long`, or `int` | `i64`, or `i32` on i686 |
| U, 0..2⁶⁴ − 1 | `uint64` | two numbers of 32 bits | | `i64` read unsigned |
| E, two words | two `uint64` | | two `long` | `i128` |
| ℤ | `*big.Int` | `BigInt` | `BigInteger` | §1b, §1c |

The smallest that holds what is proven of the value and computes what is asked of it.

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
  at a word position, a value whose proven fact is in S is r(v), `big-word` (in U and not in S, `big-unsigned`, ℤ ⇀ U, on a target that has the unsigned word, ADR 0234), the retraction ℤ ⇀ S that
  is the inclusion `big-of`'s partial inverse, so r ∘ ι = id_S and r is the identity on every value
  the decision lets reach it. It is not the silent narrowing [unbounded-rung.md](../unbounded-rung.md)
  §3 refuses: that one is applied without a proof and loses a value; this one is applied only with
  one and loses nothing. Each host's is exact on S (`Int64()`, `Number`, `longValue()`; K(ℕ\*)'s
  `word` reads its first digit and its sign). A value whose fact leaves the word is refused as
  before. From fixed limbs it is refused by name, owed.
- **A name a test gives a value is held by what the test shows** (ADR 0234): in the arm of `if n >= 0 && n <= 1000`, with n of any size, n is a word, r(n) taken at the
  arm's head, and the arm's arithmetic is the word's. Where the arm wants n itself it has it. A use as a word, an index or a host's parameter, asks nothing of the value the
  word was tested of: `y = n * n * n; if y >= 0 && y < 10 { t[y] }` holds y exactly.
- **A word against a constant past the words is decided** (ADR 0234): s < c for every s ∈ S where c is above S, so the test is its answer and the arm it rules out is dropped. What is
  computed where no execution arrives is any number, 0. A test between two words stays a test.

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
| past that, on a target with none | a table of numerals, K(ℕ\*)'s, each in storage of its own that the table owns: a store frees what it writes over, and the table's death what it holds. At an entry point, whose callers are C's, the word, and refused past it |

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

## 2. Leaving the word

An operation whose result is not proven in S, U or E is computed in ℤ, and the compiler says so (*"1 operation(s) past every word and the double word, held
exactly"*); `-words` refuses it instead. It is refused only where the value must be a word: where a claim says so, at an entry point's result of a set, at a host's
parameter, in a table that is fixed (§1d).

**`-checked`** keeps every value in the word, and turns an operation that is not proven to stay there into one that stops the program with its reason. Every operation is
then proven, trapped, or closed on the word, or the program is refused. **Closed on the word** (Lemma C): where every other operation is proven or trapped, each value
held is in W at run time, so an operation from W into W needs no trap: on a two's-complement word `~`, `&`, `|`, `⊕`, `>>` and `mod`; on JavaScript's symmetric one
negation, `/`, `>>` and `mod`, and not the bits, −(2⁵³ − 1) & −2 being −2⁵³. Trapping costs 1.2 to 4.5 times
([checkcost](../../gauntlet/results/checkcost-2026-08-19.md)), so it is asked for.

## 3. Division rounds toward zero

−7 / 2 is −3 and 7 / −2 is −3, as on every host. The quotient that rounds down is `(a - a mod m) / m`, and for a power of two `a >> k`.

## 4. The remainder takes the dividend's sign

−7 % 2 is −1, so (a / b) · b + a % b = a. `mod` is the one in [0, m).

## 4a. The quotient at the word's corner

**Theorem.** For b ≠ 0, |a / b| ≤ |a|, with equality iff |b| = 1; and |a % b| < |b|. *Proof*:
|a / b| = ⌊|a| / |b|⌋ under truncation, and |a| / |b| ≤ |a| with equality iff |b| = 1; the remainder
is a − b·(a / b), of the dividend's sign and smaller than |b| (§4). ∎

So on a word [−2ⁿ⁻¹, 2ⁿ⁻¹ − 1] a quotient leaves it at exactly one point, −2ⁿ⁻¹ / −1 = 2ⁿ⁻¹, and a
remainder never does. On a symmetric word (JavaScript's ±(2⁵³ − 1)) neither leaves it.

| −2⁶³ by −1 | Go | the JVM | LLVM |
|---|---|---|---|
| `/` (ℤ: 2⁶³) | −2⁶³ | −2⁶³ | `sdiv` undefined |
| `%` (ℤ: 0) | 0 | 0 | `srem` undefined |

**Decision: `/` is decided like `+`** (§2, ADR 0019): the quotient's interval is computed exactly and
the operation is refused unless it is proven inside the word, or trapped under `-checked` by the
target's checked form. The transfer is exact by monotonicity: on a region where b keeps its sign,
truncating division is monotone in each argument, so its extremes are at the region's corners, and a
divisor straddling 0 is two regions, [lo, −1] and [1, hi] (b ≠ 0 is §5's obligation). A quotient is
refused exactly when the facts allow a = −2⁶³ and b = −1. **`%` is not counted**, since it cannot
leave the word; a target whose instruction is undefined or traps at the corner realizes it with −1
as its own arm (a % −1 = 0), as windows' `lang.rem` does.

The checked forms: Go's tests `b == −1 && a != 0 && a == −a` (−2⁶³ is the one nonzero x with
x = −x in two's complement), the JVM's `Math.negateExact` at −1 (JDK 18's `Math.divideExact`,
written for 17), and LLVM's arm at −1 is `0 − a` by `ssub.with.overflow`, a trap when it overflows.

## 5. Division by zero

A zero divisor is outside `/`, `%` and `mod`: `b != 0` is an obligation, and a program that does not establish it is refused, wherever it would have stopped or, on
JavaScript, gone on with `Infinity`.

```oro
export fn share(total ∈ 0..999, n ∈ 0..9) (Int) { if n == 0 { 0 } else { total / n } }
```

Its header may say it, `where n != 0` or `n ∈ 1..9`, and the caller then owes it.

## 5a. There is one zero

−1 / 2 is 0 on every target. JavaScript's own quotient is −0, printed as `-0`, so its realization adds 0, which maps −0 to 0 and every other number to itself. It shows only
where the quotient is printed as it comes, which is what the differential case `negative-zero` prints.

## 6. Integers and numbers

`Int` is a subset of the language's numbers ([numbers.md](numbers.md)), so `n == 1.0` is asked in ℚ, where 1 and 1.0 are one number. **A double of the host's is a number with a
rounding**: an integer enters F64 exactly within ±2⁵³, a host's `F64` parameter included (`math.Sqrt(n)` with n proven within it), and what is computed of a double and an integer is rounded where the program says, `round(F64, a + x)`; unrounded
it is refused. A number becomes an integer by `round(Int, x)`, whose mode may be given, defined for every number, there being no NaN and no infinity among them.

## 11. Constants

`2^62 + 2^62` is 2⁶³ while compiling as when run: closed arithmetic is ℤ's at every size, and a constant past the word is the host's integer, made once
([ADR 0157](../decisions/0157-a-constant-of-z-is-the-hosts-own.md)), except where one machine word or two hold it and each of its uses: then it is that row's literal, so `x < 2^125` makes
no x an integer of any size ([ADR 0252](../decisions/0252-a-constant-is-the-literal-of-the-least-row-that-holds-its-uses.md)). A division by a constant 0 is not computed but refused where it is.

## 12. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `x + 1`, x in the whole word, answered in the word | *"the body does not establish … its result is [-9223372036854775807, 9223372036854775808]"* |
| the same answered as `Int` | accepted: the host's integer |
| `a / b`, b in −9..9 | *"`/` requires b != 0, which does not follow here"* |
| `a / b`, a in the whole word and b ≠ 0, answered in the word | refused: −2⁶³ / −1 is 2⁶³ (§4a) |
| `1 << a`, a any integer | *"`<<` requires a >= 0"* |
| `a mod 0` | *"mod requires m > 0, which is false, with m = 0"* |
| `a ^ n`, n in −1..9 | *"`^` requires n >= 0"* |
| `a ∈ 9..0` | *"the set 9..0 is empty"* |
| `a + x`, x a double | *"a number of N made from doubles and not rounded"*: round it |
| `a ∈ Int` at an entry point on windows | refused: its callers are C's, and C has no integer of any size |

## 13. Not built

- The bits above the word on fixed limbs.
- A shift by a count of any size: `k ∈ Nat`, whose own set is past the word, is refused where `k ∈ 0..` a bound is not.
