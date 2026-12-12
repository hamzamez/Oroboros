# crypto/ecdsa and crypto/elliptic: the signature's relation, computed over the language's integers, 2026-12-12

**What it was.** Two packages by golib's method, and a program that is the mathematics itself: the group of a curve, the signature
and its verification, written over ℤ in the language and held against Go's. It found two faults of the compiler, both fixed.

**The algebra** (the files' headers).
- **A curve's points are a cyclic group E of prime order N**, y² = x³ − 3x + B over ℤ/P with a point at infinity, k ↦ k·G an
  isomorphism ℤ/N ≅ E.
- **A signature of e is a pair in a relation**: r = x((e·s⁻¹)·G + (r·s⁻¹)·Q) mod N, Q = d·G the public key. Sign draws one of many,
  and Verify is the relation's characteristic function.
- **The relation has a symmetry**: x(−P) = x(P), so (r, N − s) is in it where (r, s) is. A signature can be changed into another of
  the same digest without the key.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/ecdsa.oro`, and `ecdsaReference` in golib_test.go. The program's points are Jacobian triples of `Int`, its
inverses Fermat's, its scalar products by the scalar's bits; the same definitions serve the four curves.

| law | printed |
|---|---|
| **group**: at P-224, P-256, P-384 and P-521, N·G is the point at infinity and (N + 1)·G is G | true true, four times |
| **key**: d·G computed here is the public key Go derives from RFC 6979's d | true |
| **vector**: the signature computed here from RFC 6979's nonce is the RFC's (r, s) | true true |
| it is accepted here and by Go, and refused of another digest by both | true true false false |
| **twin**: (r, N − s), another pair, accepted here and by Go | true true true |
| **signed**: five digests, Go's signatures verified here and ours by Go | 5 |

Every integer past the word is the language's, held by Go's `*big.Int`. The whole program runs in 0.46 s.

## What failed first

- **A guard refused as no fact: `times requires p > 0, which does not follow here`, under `if p > 0`.** p is a curve's constant, a
  host's result typed `big`, the host's integer of any size, which is the language's ℤ (ADR 0219). The claims' prover took as integers
  the words and the unsigned word only, so a comparison of p was a proposition of its own and told nothing to the claim, which was of p
  as a term. **The logic's integers are ℤ, whatever holds one**: `isZ` (ir/prove.go) is asked by the prover, its invariants and its
  tables, and `isInt`, the word's, stays with the passes that choose what holds a value. `PlantBigNoInteger`.
- **Behind it, a program the compiler could not build: `IR_P does not verify: %1 is big and flows into (gt …), which is int`.** Of
  `bi.SetBytes(b) > 0`, where the host's integer is the only one past the word. A host's `big` parameter asks for the rung that holds
  such values (ADR 0219 item 5), and a host's `big` result did not, so the comparison was the word's. It was refused by the verifier,
  never wrong. `holdsWide` asks for both now. `PlantHostBigResultUnasked`.
- `TestAHostsBigIsAnIntegerToTheLogic` holds both, with three false claims of such a value refused: no bound is known of it, a guard
  gives what it says and no more.

## Paid and bought

| | |
|---|---|
| compile time | unchanged: freq 5,039 → 5,093 ms, des 301 → 330, `wc` on windows 1,954 → 1,946 (the best of seven, the instance store off), the fixes of this day together |
| run time, code size | the corpus's emission byte-identical |
| compiler | `ir/prove.go`, `ir/builder.go`, the readers in content, invariant, tablerows and numclaim: about 30 lines, two faults |
| refusals | programs over a host's integers accepted; none added |
| language lines | none |
| declarations | crypto/elliptic: Curve, CurveParams, the four curves, Params, the seven constants; crypto/ecdsa: the keys, GenerateKey, the two parsers, Sign, Verify, SignASN1, VerifyASN1, Bytes, PublicKey; crypto/rand's Reader |
| coverage | 1,987 of 2,819 → 2,005 of 2,865 (crypto/ecdsa 11 of 29, crypto/elliptic 6 of 17, crypto/rand one more) |

## Not built

- What Go deprecates: the group's operations on raw coordinates, the keys' X, Y and D, elliptic's GenerateKey, Marshal, Unmarshal.
- Equal, Public and PrivateKey.Sign (the crypto package's interfaces), ECDH, the compressed points.
