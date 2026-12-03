# A quotient of the double word by a constant: the reciprocal's product where the division is emulated (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 4: why the JVM by the theory stayed 1.11–1.20× on its
divisions (`q7`, `m7`, `three_quarters`), read by the algebra first.

## What the algebra read

- **Both forms divided by Knuth.** The JVM printer's own code and the theory each end in `oroDivlu`, Algorithm D in base 2³²:
  two hardware divisions of 64 bits, a normalization and correction loops. So the theory's 1.1× lay around the division, in its
  surroundings. The JVM printer has none of the laws the Go printer got today (readonce, printerlaws): 2⁶⁴ − 1 is printed by
  its spine, a shift by 63 guarded against 64, copies bound.
- **The division itself is the larger cost, and it has a better form.** A division by an invariant integer is a multiplication
  by its reciprocal (Granlund and Montgomery 1994; Möller and Granlund 2011, Algorithm 4 and Theorem 1):
  - d is normalized, n = d·2ˢ with 2⁶³ ≤ n < B, and its reciprocal is v = ⌊(B² − 1)/n⌋ − B;
  - the 2-by-1 division with u₁ < n costs one product of two digits, a few sums and at most two corrections.

## What was built

- **`emit/double.oro`'s `divqr` and `remqr`**, the algorithm in the language over two digits. n and v fold exactly at each
  instance (ADR 0156), and s = clz(d) is the instance's second constant, given by its builder; no operation of the language
  counts leading zeros.
  - Its claims are the decision's own: u₁ ≤ (d − 1)·2ˢ + 2ˢ − 1 = n − 1, through `|`'s bound a + b; and the remainder in
    [0, d − 1], since in the last correction's arms r < n by the guard and r − n ≤ B − 1 − n < n.
  - The first correction is written by its borrow, with no branch. [r₁ > q₀] is the borrow of q₀ − r₁, the kernel's high digit
    in {−1, 0}, so the correction is q₁ + c and r₁ + (c & n), ℤ's `&` being 2-adic. As a branch it fired on two dividends in
    three, was mispredicted, and `q7` took 5.3 ns.
- **The choice is the target's data.** `repr divide emulated` on the JVM states that its 2-by-1 division is no instruction
  (`Reciprocal`). The expansion takes the reciprocal there and the kernel's division where the division is the host's (Go's
  `repr divide host`, `bits.Div64`, a `DIVQ`).
- **`TestTheDivisionByAnInvariantIsItsReciprocal`**: the instances at eleven divisors, from 3 to 2⁶² − 1 (s = 1), on Go and the
  JVM, run over ℤ on the edge dividends and 400 random ones, each answering ⌊x/d⌋ and x mod d. The fault,
  `PlantRecipOneCorrection`, drops the first correction, and 3,076 answers come out wrong.

## What was measured

- **The algorithm, exhaustively at β = 2⁸**: every normalized divisor, every u₁ < n and every u₀, 6,275,072 dividends, none
  wrong. The first correction fires 4,186,087 times and the second 7,748 times: needed, rare, and right as written. At 2⁶⁴ no
  random dividend reached the second correction in 8×10⁷ samples.
- **Go** (one module, both texts, one window; the machine busy): `q7` 2.43 → 4.14 ns and `m7` 2.44 → 3.84 ns with the reciprocal,
  `three_quarters` even. This core's `DIVQ` is about 10 cycles, shorter than the reciprocal's dependent chain. So Go keeps the
  kernel's division.
- **The JVM, the division alone** (one class, interleaved): Knuth's 5.6–7.0 ns against the reciprocal's 3.1–3.3, a ratio of
  0.44–0.57, the answers equal on 1,024 inputs.
- **The JVM by the theory with the reciprocal**, against the JVM printer's own code, `double-word`'s seven exports (Java 17,
  C2; one JVM, alternating order, 5 warm-up and 9 measured rounds, the median ratio and its range; answers equal on 2,048
  inputs):

  | export | printer | theory | ratio |
  |---|---|---|---|
  | q7 | 6.50 ns | 5.83 ns | 0.90 (0.85–0.95) |
  | m7 | 9.02 | 7.74 | 0.86 (0.80–0.96) |
  | three_quarters | 3.03 | 3.03 | 1.00 (0.96–1.12) |
  | mid | 3.53 | 3.65 | 1.03 (0.98–1.08) |
  | cmp | 4.00 | 4.53 | 1.14 (1.02–1.21) |
  | overflows | 4.52 | 4.30 | 0.94 (0.88–1.03) |
  | fits | 2.54 | 2.56 | 0.97 (0.88–1.12) |

  The divisions are now the theory's win. `cmp` is the one still slower, and its text shows why. The JVM printer writes 2⁶⁴ − 1
  by its spine, `l & (2⁶⁴ − 1)`, an unsigned comparison with 0 the facts decide false, and the signed order as the flipped
  unsigned one, `compareUnsigned(h + 2⁶³, 2⁶³)`, which is h < 0. Those are the Go printer's laws, missing from the JVM's.

## What failed first

- The first form's correction was a branch: 5.3 ns on Go where the division took 2.4 (above).
- Its mask, `(w >> 64) mod b` alone, was refused: a bare `mod b` of a word in {−1, 0} is no ring operation (ADR 0082's `mod`
  past the signed word, not built). The borrow goes into the sum, q₁ + c mod B, and into the 2-adic `&`, with no `mod` of its
  own.
- The fault was first planted on the second correction, which no random dividend reaches. It moved to the first.
- Heredocs ate `\n` twice in Go string literals; fixed with Edit.

## Paid and bought

- **Emitted text**: none. The JVM runs the expansion only under a measurement's switch, removed, and Go keeps `divq`.
- **Run time**: none yet on any program. On the JVM by the theory the divisions are 0.86–0.90× the printer's, measured above.
- **Compiler lines**: `emit/double.oro` +40 (the theory, in the language), `emit/doublefunc.go` +15, `ir/expanddouble.go` +20,
  `ir/double.go` +8, `emit/target.go` +6, `targets/java/lang.oro` the declaration. Planted fault `PlantRecipOneCorrection`, and
  `PlantDivisionByKernel` for the choice.

## Not built, next

- **The JVM by the theory**: the JVM printer's laws first (a closed value folded, an identity, a comparison the facts decide, the
  flip of the signed order), then the expansion on the JVM, then its E code deleted but the kernel, as gokernel did on Go.
- The reciprocal on LLVM: windows keeps E as its own `i128`, and LLVM's `udiv i128` by a constant is its own lowering,
  unmeasured.
