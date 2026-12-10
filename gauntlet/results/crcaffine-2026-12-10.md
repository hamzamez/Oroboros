# A CRC is affine over GF(2), 2026-12-10

**What it was.** hash/crc32 was declared and its acceptance program stated its monoid action (`Checksum(x ++ y) =
Update(Checksum(x), y)`), but not the CRC's own algebra.

**The algebra.** A CRC is a polynomial remainder over GF(2): the message read as a polynomial, multiplied by x³², reduced
modulo the generator. Reduction is linear over GF(2), so the remainder is a linear map of the message. Go's CRC-32 conditions
it on both sides, with an initial register of 0xFFFFFFFF and a final complement. For a fixed length n that adds a constant, so
crc is affine on the messages of length n:

  crc(x ⊕ y) = crc(x) ⊕ crc(y) ⊕ crc(0ⁿ),   |x| = |y| = n,

with crc(0ⁿ) the translation, nonzero for n ≥ 1. The law holds for every generator, since it uses only linearity.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/hash.oro` gains `affine`, and `hashReference` gains the same in Go. The section uses a pair of
messages at each length n = 1..64, and x ⊕ y is a table rule of ⊕ given to the host, proven a byte table (golibcbc-2026-12-09).

| law | printed |
|---|---|
| the affine law at all 64 lengths, for IEEE's polynomial and Castagnoli's; crc(0ⁿ) ≠ 0 at every length, so not linear | 64 64 |

The program's 32 operations and its loop are all proven. Nothing failed first.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines, declarations | none |
| coverage | unchanged |

## Not built

- crc64's affine law (the same theorem, another degree), and CRC's combination of two checksums by the shift operator, Go's
  `crc32` having no such function: each when a program needs it.
