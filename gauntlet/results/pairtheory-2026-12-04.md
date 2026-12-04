# JavaScript's pair is the double word's theory at a digit of 32 bits; the third printer has the printers' laws (2026-12-04)

Assessment-2026-12-03b §5 item 4, iota-research §5 item 3: `ir/pairs.go`'s expansions replaced by a theory. The plan named this
the third printer's deletion.

## The algebra

The double word E is ℤ/B² over two digits of ℤ/B, with B = 2⁶⁴ on Go and the JVM (emit/double.oro). JavaScript's unsigned word U
(ADR 0151) is ℤ/2⁶⁴ over two digits of ℤ/2³². That is **the same theory at B = 2³²**. Every law of the one is a law of the other:
the sum's carry, the borrow, the product's high digit ⌊aₗbₗ / B⌋ + aₗbₕ + aₕbₗ mod B, the lexicographic order, the shifts' bits
crossing between the digits. Each is a law of arithmetic in base B, and none depends on B. So the theory takes its digit's width
as its one parameter, `width`. B, the top bit and the mask are folded from it exactly (ADR 0156), and an instance is the theory
with that one definition replaced. The width is a function of the target: the unsigned word's 64 where a target holds U as one
word, 32 where it holds U as a pair (`emit.DigitWidth`).

One law depends on the host: **the kernel's product**, two digits multiplied into two. Go multiplies two 64-bit digits into two
(`bits.Mul64`), and so do the JVM (`multiplyHigh`) and LLVM (`i128`). JavaScript cannot: two 32-bit digits' product passes its
word, 2⁵³. There the kernel is the schoolbook product in base H = 2^(width/2): four partial products each below B, a middle sum
below 2B, and the high digit a₁c₁ + ⌊mid / H⌋ + ⌊lo / B⌋, which the decision bounds below B itself. That is the theory's second
parameter, `kernel`, false on a pair target. A constant `if` on it is folded by staging, so neither instance carries the other's
arm. This is the law `ir/pairs.go` wrote by hand with 16-bit digits, now stated once for any width.

Added for the pair: `eand`, `exor`, `enot` (ℤ's 2-adic bit operations digit by digit), `erem~k` (x mod 2ᵏ on both digits), and
the order's `leu` and `ne` beside `ltu` and `eq` (x > y is y < x, x ≥ y is y ≤ x).

## What was built

- **`emit/double.oro`** takes `width` and `kernel` as its parameters. The width-64 instance prints byte-identically on Go and the
  JVM: the full check's emission changes no Go or JVM file but the law below.
- **`ir/pairs.go`**: every ring, bit, shift and remainder operation, and every comparison, of a value held as a pair is its
  theory instance, inlined at its site (`theory`), at its constant digits partially evaluated (`fn@x_0_x_x`), as
  `ir.ExpandDouble` has it on Go. The theory's own instances are no program's: `SelectPairs` skips them, so a value past the word
  there is refused, never a pair. Without that skip, the planted fault's instance expanded itself under the registry's lock.
  A shift by 0 is the identity, outside the theory's 1 ≤ k.
- **The printers' laws on the third printer** (`ir/js/laws.go`, `ir/plan/laws.go`). JavaScript now has fold and identity, as Go
  and the JVM have had since printerlaws and jvmlaws. Two laws join all three printers:
  - **the absorbing element**: x · 0 = 0 and x & 0 = 0, whatever x, so the fold knows them (heron's `v75 * 0` is `0` on Go, the
    JVM and the browser);
  - **a realization is its operation** on its proven domain (ADR 0088): `js.xor-u32` is ℤ's ⊕ there, so x ⊕ 0 is x.

  A number holds an exact integer within ±(2⁵³ − 1). A wrapped operation's representative is the target's spelling's, so only 0
  is folded there.
- **Tests**:
  - `TestThePairIsItsTheory` (ir): every operation at width 32, and the order, against ℤ/2⁶⁴ by the IR's interpreter on 30 values,
    `PlantPairKernelHost` refused;
  - `TestJavaScriptHasThePrintersLaws` (cmd/gen): each law on a corpus program where it applies, each of its four planted faults
    seen.

## What was measured

- **Answers**: the differential agrees on every case on four targets.
- **Proofs**: 14,506 of 14,520 → 14,335 of 14,349 operations; loops unchanged. The 171 removed from both sides are the
  operations `ir/pairs.go` wrote, which were counted as the program's. They are now the theory's: decided under the site's facts,
  and counted only if unproven, as E's are on Go. fnv64 on the browser counts the program's own 3, not 16.
- **Emitted text**: 18 changes in 12 programs:
  - the pair's 7 on the browser and node (fnv, fnv64, fnv64-fold, pairs, codecs, pe);
  - the laws' 5 (heron on three targets, ledger, bits-edges), and the JSON tree's `+ 0` offsets on the browser, in the gauntlet.

  The pair's text grows 4–8%. The theory's `mod B` fuses into the browser's 32-bit wrapping chain, each term coerced
  (`(a | 0) + (b | 0) | 0`), where the pass wrote one exact sum and a mask.
- **Run time** (the quiet machine, 2026-12-04 01:26, each case a node process pinned to the P-cores, six rounds alternated, the
  median against `ir/pairs.go`'s text):

  | case | pairs.go | the theory | ratio |
  |---|---|---|---|
  | fnv64 | 254.9 ns | 244.9 ns | 0.961 |
  | fnv64-fold | 218.6 ns | 217.0 ns | 0.992 |
  | pairs | 90.8 ns | 85.2 ns | 0.938 |
  | codecs | 118.1 ns | 117.2 ns | 0.992 |
  | the JSON tree (the laws' `+ 0`) | 8,276 ns | 8,431 ns | 1.019, the ranges overlapping (8,162–8,506 against 8,108–8,561) |

  No slower, and faster on three. Why is not measured: a candidate is the coerced chain, each `| 0` keeping V8's value a small
  integer where an exact sum past 2³¹ is a double until it is masked.
- **Compile time**: `cmd/check -timing` on the quiet machine judged nothing: its sweep's median compile read 1.38× the table, and
  the five compiles at the median, paired serially on one P-core against the baseline's `gen` (ae4f4d5), read 1.00×. The sweep's
  load, then, not the compiler.

## Paid and bought

- **Compiler lines**:
  - `ir/pairs.go` 1,228 → 1,236: its expansions (−122) became one call of the theory (+130 with the order's dispatch);
  - `emit/double.oro` +62 (the parameter, the kernel by halves, five operations);
  - `emit/doublefunc.go` +68 (the sets at a width);
  - `ir/js` +106 (the laws), `ir/plan/laws.go` +38.

  The pair's arithmetic is now stated once, in the language, beside E's. What `ir/pairs.go` keeps is the choice of which values
  are pairs, its regions' joins, and the conversions at its boundary (a word into digits, digits into the word signed, a
  `BigInt`'s halves), which are ρ's and ι's.
- **Rules made less general**: none. A shift by 0 is now the identity; the theory's instance at k = 0 is not built.
- **Book**: chapter 1's `exact` prints `(3 === 3)` and chapter 7's `next` the wrapping chain; both listings regenerated, the
  book session told (exchange L31).

## Not built

- **The conversions as the theory's**: a word into its digits, (x >> 32, x & m), and back read signed, sread(h)·B + l ascribed.
  They are ρ's boundary, the same in every carrier.
- **One expansion for every two-digit carrier**: `ir.ExpandDouble` on Go and the JVM and `ir/pairs.go`'s rewrite walk the same
  regions, joins and loop variables; iota-research §5 item 4 makes them one.
- **Fusion's spelling on the browser**: the wrapped 32-bit chain coerces each term, where an exact sum and one mask is the same
  value; measured no slower (above), so it stays.
