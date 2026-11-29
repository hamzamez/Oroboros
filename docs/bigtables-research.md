# A table of integers of any size

2026-11-29. hamza (2026-11-22): "put the research note on the plan", the book's finding 119. `Array(Int)` is
the set of functions [0, n) → ℤ, and a table's element is a word by storage (integers.md §1a), so a store is
a sink whatever the table's set is and the tour's `prefix_sums` is refused. This note derives what an
element's representation is; it decides nothing, and §7 lists the decisions.

## 1. What a table of integers is

T = Σ_n ([0, n) → ℤ). Nothing in its meaning names a word: the word is ρ's choice for one integer, and for a
table the choice is made once for a whole class. Theorem D′ (literal-elements.md): all the tables that flow
into one another, a *class*, hold their elements in one representation, ρ_T of the hull of everything
stored in the class. Its rungs today: bytes and the host's narrower integers where a declaration fixes one,
S, and U past S (ADR 0083 item 5). It stops there. **The rule is already right and its ladder is one rung
short**: a class whose hull leaves S and U has no rung, and the store is refused in its place.

## 2. The rung, by the algebra

Let H be the class's hull and B = max bits of |h|, h ∈ H (∞ where a fact does not bound it).

**Theorem 1 (a bounded class is a table of words, by currying).** For B < ∞ let w = ⌈(B + 1)/64⌉ words.
ℤ ∩ (−2^(64w−1), 2^(64w−1)) embeds in [0, w) → 𝔹⁶⁴ (two's complement, or Z(V_w)'s sign and magnitude, ADR
0098), so

    [0, n) → ℤ  ⊇  [0, n) → ([0, w) → 𝔹⁶⁴)  ≅  [0, n·w) → 𝔹⁶⁴

by currying, the isomorphism that already flattens a table of tuples (products.md). Element i is the segment
[iw, iw + w). *No pointer, no inner table, no release*: one region of n·w words, released as any table is.

**Theorem 2 (an unbounded class is a table of owned numerals).** Where B = ∞ an element's size is data, so
the class is [0, n) → ℕ*, each element a numeral of its own length. On a host with integers of any size
(Go's `*big.Int`, the JVM's `BigInteger`, JavaScript's BigInt) that is the host's array of them, and the
host collects. On the LLVM layer it is a table of numerals, each K(ℕ\*)'s table (ADR 0099): *a table inside
a table*, R1's unbuilt storage, with three operations more than a table of words has:
- a store releases the numeral it overwrites (the element is owned by its place: linear logic's
  replacement, `free(b[i]); b[i] = x`), and takes ownership of the one it stores;
- a read borrows: the numeral's life is the table's, or the next store to that index, so a value read and
  kept past a store is copied (Perceus's borrow; W11 decides the release per element, as ADR 0096 does per
  table);
- a table's release releases each element, an O(n) walk.
An *immutable* table made in one pass (a graph, a rule, a build whose elements are written in order) has a
second form, the concatenation of its numerals and the table of their offsets (compressed rows): two
tables of words, no inner table. It exists only where each index is written once and in order, which the
build's store chain decides.

**Theorem 3 (the mixed case is the join).** Both forms are representations of one class by Theorem D′, so a
class takes the least that holds it: S, U, w words (B < ∞), numerals. Any value held otherwise crosses by
ι or r at the store and the read, as a word and U do now.

## 3. What each target does

| | B ≤ 63 | 64 | B < ∞ | B = ∞ |
|---|---|---|---|---|
| Go | `[]int` | `[]uint64` | `[]*big.Int`, or `[]uint64` of n·w | `[]*big.Int` |
| JVM | `long[]` | `long[]` unsigned | `BigInteger[]`, or `long[]` of n·w | `BigInteger[]` |
| JavaScript | `Number[]` | the pair | BigInt array | BigInt array |
| windows | i64 | i64 | i64 of n·w | a table of numerals (R1), or refused |

Every host but windows holds all of it today with no storage question. Windows holds Theorem 1's half with
none either, and lacks only B = ∞.

"Emit at the highest layer the target natively provides" says the host's integers where it has them; a flat
`[]uint64` on Go is an optimization a measurement must ask for (each `*big.Int` is an allocation and a
pointer to it; a flat row is neither, and every operation on it is a limb loop of ours).

## 4. What changes in the rules

- **A store is no sink where its class can take the value** (ADR 0150's rule carried over: a set is a claim
  and ρ alone chooses; a refusal only at a sink). It stays one where a declaration fixes the class: a host's
  table, `Array(0..255)`, an export's parameter.
- **The consent is ADR 0150's**: the class's elements in ℤ are reported, `-words` refusing them. `Array(Int)`
  at an export is ℤ's table (ADR 0147's rule for one integer: ρ of its set at the boundary), so
  `export fn prefix_sums(…) (Array(Int))` answers the host's array of integers of any size, and one whose
  elements are proven in S says so by its claim, `(Array(0..2^40))`. **This changes an export's type in the
  host's language**, where it is `[]int` today: the one decision with a cost outside the compiler (§7.1).
- **A map's values and keys** follow: a value is an element (Theorem D′ over the cell table, ADR 0120); a key
  past the word is finding 111, waiting on its trigger.
- **Facts**: the hull is widened at a loop's head as any interval is, so a `fibs` table (b[i] := b[i−1] +
  b[i−2]) has H = [0, ∞) and takes B = ∞ even where the trip count bounds it. A table's element bounded by a
  function of its *index* (b[k] < 2^(k+1)) is a formula over the elements (ADR 0177's invariant), and would
  give B = n + 1: sound, and not needed for the rung.

## 5. The programs

1. The tour's `prefix_sums`, refused today on every target: H = [0, 255·(2⁶³−1)], B = 71, so w = 2 (Theorem 1).
2. `fibs(n)`: B = ∞ by the widened hull, the host's integers on three targets.
3. Pascal's triangle row by row, the same shape with a read and a write of one class.
4. A product table of factorials, `lib/num`'s own.

## 6. The order, if taken

1. **The spec**: integers.md §1a's last line and tables.md §2's, literal-elements.md's ladder; conformance
   cases: `prefix_sums` at a bound past the word on every target, a class joined from a word and a big.
2. **The three hosts with integers**, B < ∞ and ∞ alike, by `*big.Int`, `BigInteger`, BigInt: the classes'
   rung on the IR (`ir/final.go`, `ir/big.go`), the store no sink, conversions at the store and the read.
3. **Windows for B < ∞** by Theorem 1, the flattening of products.md.
4. **Windows for B = ∞**: refused by name until R1's table inside a table, then Theorem 2.
5. The book's §1.8 and chapter 7.

## 7. Decisions for hamza

1. **An export's `Array(Int)`**: ℤ's table (recommended by the algebra: ADR 0147 decided the same for one
   integer), or the word's table unless its set says otherwise (nothing changes for a caller in Go). The
   first changes the emitted type of every export declared `(Array(Int))` whose elements are not proven in
   the word by its body; the second keeps finding 119 for exactly those.
2. **B < ∞ on Go and the JVM**: the host's integers (recommended until a measurement asks), or the flat row.
3. **Windows at B = ∞**: refused by name until R1 (recommended), or R1's table inside a table first.
4. **Where in the order**: before the run table (it has a program), as the plan's table has it.
