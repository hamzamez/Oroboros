# Algorithm D in place, for every division (2026-12-16)

The token step (tokentree-2026-12-16) measured each operation on numerals of any size against Go's `math/big`. Only the
division was slower than Go: 2.10× on a 991-digit dividend by a 496-digit divisor. The profile put 98.7% in `nat.div`, which
allocated one table per quotient digit (`msub`, then `addv` for each correction) and copied the remainder into it.

## What changed

- **`div` and `rem` run Algorithm D in place** (`dmach`, `targets/llvm/nat.oro`), on the rendering's own steps: D3 is
  `kq4`, D4 `kmsubrow`, D6 `kaddrow`. One buffer per division holds the normalized dividend, plus one word for q̂. At the end
  the buffer is quotient and remainder·2^s. A divisor of one digit goes to the 2-by-1 division (`qsmall`; the remainder by
  its own loop).
- **The library has one Algorithm D, not two.** `qhat`, `msub`, `addv`, `fix1`, `back`, `topcmp`, `slice`, `unnorm` and
  `wdig` are deleted: about 130 lines.
- **`kmsubrow` reads the window's next word a step ahead.** Read, subtracted and written at one place, LLVM folds the three
  into one `sbbq` on memory. That put the memory operation inside the borrow's dependency chain, and the in-place division
  was then 22% *slower* than the old one, which wrote to a separate table. With the read a step ahead the read and the write
  are two places, and the borrow's chain is `bt`, `sbb`, `setb`.
- **One fact no interval carries is stated where it is read:** a ≥ b puts the quotient's length at 1 or more. The old
  division had the same arm.

## Forms of D4's step, measured

Each form standalone in LLVM IR, 10⁹ digit steps, same inputs, one checksum (scratchpad `carry/`):

| form | ns per digit |
|---|---|
| A: one pass, the borrow a bit, read and write at one place | 1.26 |
| B: Go's two passes, the product row then the subtraction (unrolled by 4) | 1.05 |
| C: GMP's `submul_1`, the borrow folded into the carry word, c′ = ⌊p / B⌋ + borrow | 0.77 |
| C, unrolled by 4 | 0.76 |

In the library, the division benchmark (best and median of 9, interleaved):

| form | best | median |
|---|---|---|
| A with the read a step ahead | 3,695 ms | 3,741 ms |
| C | 3,918 ms | 3,985 ms |

A with the read a step ahead is kept. Its chain and C's are as long (three instructions a digit); C's standalone lead was
over A *without* the read ahead. Writing C in the language taught one thing about the printer: a borrow written as a
difference's sign (`cur − lw < 0`) is held in the double word and carried into `llvm.x86.addcarry` as a value, which the
backend cannot feed from the subtraction's flag, and the step was twice as slow. Written as `cur < lw`, it is the flag.

## Measured

- **The division benchmark:** 4,085 → 3,695 ms (Go 1,938, so 2.10× → 1.91×).
- **π at 6,000 digits** on windows, code placed alike (`layouts.py`, 3 orders × 7 runs, plain and aligned): 542 → 459 ms.
  Go by hand: 435 ms, so the ratio is **1.25 → 1.05**. The output is the same (md5 aacf3f6d…).
- **Answers:** 1,312 quotients and remainders, by every sign, one-digit and many-digit divisors and quotients of 0, are the
  same on windows, windows32 and Go (scratchpad `ops/qr.oro`).

**What is left of the division's 1.91×** is algorithm, not kernel. Past 100 words (`divRecursiveThreshold`) Go divides
recursively (Burnikel–Ziegler), with Karatsuba products. Classification: **not built** (kernels-research §7: the design's
postponed items). π's divisions have one-digit quotients and do not meet it.

## Paid and bought

- **Run time:** π 15% faster; the division by a 496-digit numeral 10% faster.
- **Library lines:** about −130 in `nat.oro` (one Algorithm D).
- **Emitted text:** every windows program that divides numerals of any size; counts in the check's accept.
- **Proofs and refusals:** unchanged.
- **Compile time:** not measured apart; the check notes it.
- **Rule made less general:** none.
