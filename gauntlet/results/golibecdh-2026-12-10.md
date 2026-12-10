# crypto/ecdh: a key exchange is the commutativity of a ℤ-module, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra.

**The algebra** (ecdh.oro's header).
- **The action.** A curve's points form an abelian group E, and its scalars act on it by the group's own power, n·P. That makes
  E a ℤ-module, so scalars commute through the action: a·(b·G) = (ab)·G = b·(a·G).
- **That one equation is the key exchange.** Alice publishes A = a·G and Bob B = b·G; then ECDH(a, B) = a·B = b·A = ECDH(b, A).
- **A public key is the orbit map's image of the scalar**, PublicKey(a) = a·G, a homomorphism of (ℤ, +) into E.
- **X25519 works on the Montgomery x-line**, the quotient E/(P ~ −P), where the action is still defined because
  n·(−P) = −(n·P). The equation holds on x.
- **ECDH fails only where the shared point is the identity**, which a point of small order gives.
- **Nothing is random once the scalars are given**, so a vector fixes every value.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/ecdh.oro`, and `ecdhReference` in golib_test.go. The vector was first run in Go alone and matched
RFC 7748 as printed.

| law | printed |
|---|---|
| RFC 7748 §6.1: a·G and b·G | 8520f009…4e6a de9edb7d…2b4f |
| a·B, and b·A equal to it | 4a5d9d5b…1742 true |
| 31 bytes are no point; the zero point, of small order, refused at ECDH | no point refused |
| P-256: a·(b·G) = b·(a·G), an uncompressed point of 65 bytes, the scalar's encoding read back | true 65 true |

**The check is not vacuous.** A planted wrong declaration, PrivateKey.PublicKey calling `Public()`, was caught by
TestHandDeclarationsAgreeWithTheHost and then restored.

## What failed first

- A module inside the target file needs its own `use result`, as cipher's and url's do.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | crypto/ecdh: Curve, PrivateKey, PublicKey; X25519, P256, P384, P521; Curve's NewPrivateKey and NewPublicKey; the keys' Bytes, PublicKey, ECDH and Curve |
| coverage | 1,831 of 2,477 → 1,843 of 2,493 (crypto/ecdh joins, 12 of 16) |

## Not built

- GenerateKey (a key from a random source), Equal and Public (answering the crypto package's interfaces), KeyExchanger.
- The module law itself as a claim. "ECDH(a, B) = ECDH(b, A) for all a, b" is a law of a host's function the logic cannot state
  without the curve's group: the oracle checks it at the vector, not in general.
