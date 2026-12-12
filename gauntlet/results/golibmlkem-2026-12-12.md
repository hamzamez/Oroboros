# crypto/mlkem: an encapsulation whose refusal is a key no one sent, 2026-12-12

**What it was.** ML-KEM (FIPS 203), declared whole but its one method over the crypto package's interface, by golib's method. Its
program found a declared fact the intervals did not read, fixed here.

**The algebra** (mlkem.oro's header).
- **Decapsulate is a total function of the ciphertexts of its length.** Of one Encapsulate gave it is that one's key; of any
  other, c, it is J(z ‖ c) = SHAKE256(z ‖ c, 32 bytes), z the seed's second half. No error says the ciphertext was wrong, so a
  sender learns nothing from a refusal (the Fujisaki–Okamoto transform, its rejection implicit).
- **A decapsulation key is the function of its 64 bytes d ‖ z**, and its public key d's alone: k polynomials over ℤ/3329 in 12 bits
  a coefficient, then the first 32 bytes of SHA3-512(d ‖ k).
- **One polynomial has one encoding**: a coefficient of 3329 or more is refused.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/mlkem.oro`, and `mlkemReference` in golib_test.go.

| law | printed |
|---|---|
| **inverse**: 20 keys sent and opened, ML-KEM-768; **rejection**: the same ciphertexts with one bit changed, each opened with no error to SHAKE256(z ‖ c, 32) computed by the program, and not to the key sent | 20 20 |
| **length**: a ciphertext one byte short | err |
| **seed**: the key's bytes its seed, its public key's last 32 the first of SHA3-512(d ‖ 3) | true true |
| SHA3-256 of the public key of the seed (37j + 5) mod 256 | ab80d8eb…1587d1 |
| **encoding**: a public key read from its bytes has them; its first coefficient made 4095, refused | true err |
| 20 keys sent and opened, ML-KEM-1024 | 20 |
| a seed of 63 bytes | err |

## What failed first

- **A correct size refused: `a size is [32, 9223372036854775839]`.** The program hashes z ‖ c, a table of `len(c) + 32` bytes, and c
  is a ciphertext declared `ensure len(ciphertext) == 1088`. The intervals read of a result's length only that it equals an
  argument's, so a length declared as a number, or bounded, was no fact there, though the logic read it and the printer slices a
  digest's array by it. **`len(r) ⋈ E` is of Array(V) what `r ⋈ E` is of ℤ**, and one result is the product of one component, so
  one rule reads both (`ir/interval.go`, `componentEnsures`). `PlantResultsLengthNoFact`; `TestAResultsLengthBoundsItsSize`: a
  digest's length, a component's, and a result of which no length is said, still refused.

- **A witness went blind.** The check failed on `TestAnAppendsLengthIsItsClaim`: with `PlantAppendResultUnbound` the logic loses an
  append's claim, and `b[0]` was expected not to follow. The intervals read the same claim now, so it does. The witness is a relation of
  two unknown lengths, `len(b) > n` after the append, which the logic alone holds.

## Paid and bought

| | |
|---|---|
| compile time | unchanged: freq 5,039 → 5,093 ms, des 301 → 330, `wc` on windows 1,954 → 1,946 (the best of seven, the instance store off), the fixes of this day together |
| run time, code size | the corpus's emission byte-identical |
| compiler | `ir/interval.go`, 35 lines, one fault |
| refusals | sizes made of a declared length accepted; none added |
| language lines | none |
| declarations | crypto/mlkem: both sizes' keys, Generate, New, Bytes, Encapsulate, Decapsulate, EncapsulationKey, the six sizes; no exemption |
| coverage | 1,961 of 2,791 → 1,987 of 2,819 (crypto/mlkem joins, 26 of 28) |

## Not built

- Encapsulator, over crypto's interface; crypto/mlkem/mlkemtest, the derandomized encapsulation.
