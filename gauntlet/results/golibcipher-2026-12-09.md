# crypto/aes and crypto/cipher by a program: a block cipher, GCM's law, a keystream; the image files checked

2026-12-09, assessment-2026-12-08b's item 2 (further Go packages by golib's method), the next after
[fixedtable](fixedtable-2026-12-09.md), whose constant-length claims these declarations are made of. Time limit: a
working session, met.

## The algebra

- **A block cipher** is a family of permutations E_k of Array_b(B), the blocks of its size b, keyed by k, with
  D_k ∘ E_k = id. AES (FIPS 197) has b = 16 and keys of 16, 24 or 32 bytes; NewCipher is partial on the key's length,
  its failure a value, result(Block, error).
- **An AEAD** is Seal_k : N × B* × B* → B* and Open_k : N × B* × B* ⇀ B* over the nonces N = Array_n(B), with
  Open_k(v, Seal_k(v, p, a), a) = p, Open_k failing on any other ciphertext or associated data (with overwhelming
  probability), and len(Seal_k(v, p, a)) = len(p) + t, t the tag's length.
- **A stream** is the action of a keystream K, XORKeyStream(dst, src) = src ⊕ K, so two streams from one iv undo each
  other: x ⊕ K ⊕ K = x.
- **b, n and t are facts of a value that only the host gives**: a block's size, an AEAD's nonce length and overhead. They are
  ADR 0200's bodiless `spec`s, `blocks`, `nonces` and `overhead`, symbols of the logic. BlockSize, NonceSize and Overhead
  read them (`ensure r == blocks(self)`), and Encrypt, Seal and NewCTR owe them (`where len(nonce) == nonces(self)`). A
  program holding an AEAD learns n by asking, `ns = ae.NonceSize(a)`, and a guard `ns == 12` gives the logic
  `nonces(a) = 12` by congruence, so a nonce of twelve bytes is proven of the right length. Go panics on the wrong one.

## What the program shows

`gauntlet/stdlib/acceptance/cipher.oro`, four sections, Go the oracle (`cipherReference`):
- **fips**: AES-128 of FIPS 197's Appendix C.1, key 000102…0f and plaintext 00112233…ff, is 69c4e0d86a7b0430d8cdb78070b4c55a,
  and Decrypt gives the plaintext back.
- **keysize**: keys of 16, 24 and 32 bytes make a cipher; 15 and 33 are `crypto/aes: invalid key size n`.
- **gcm**: a nonce of 12 bytes and an overhead of 16; "attack at dawn" (14 bytes) seals to 30; Open gives it back; a
  changed byte and changed associated data are each `cipher: message authentication failed`.
- **ctr**: a keystream applied twice from one iv is the identity.

17 of 17 integer operations bounded, 8 of 8 loops proven.

## What failed first

- **A child module does not see its parent's names**: the specs, declared in `go/crypto/cipher`, were unbound in its
  `Block` and `AEAD` modules (as `use result` must be repeated). Each is qualified there, `` `go/crypto/cipher`.blocks``.
- **ADR 0191, three times, each right**: an impure call taking a table must say what it does with it. Encrypt's src is
  read and not kept (`src' == src && src' ↦ _`), and so is NewCTR's iv. Go's source shows the generic CTR clones it and
  AES's reads it as two words.
- **Seal and Open first fixed Go's dst at nil** in their templates, which the checker refused (four arguments by hand, five
  on the host). Every hand file takes an appended buffer as hash's Sum does, `dst ∈ Array(0..255) linear` handed back, and so
  do these: Seal's dst' = dst ++ Seal_k(v, p, a), its length `len(dst) + len(plaintext) + overhead(self)`. Open answers nil
  on failure, so its dst' has no length claim.

## The image files checked, as golib's method asks

The image step (golibimage-2026-12-09) never registered its files with `TestHandDeclarationsAgreeWithTheHost`, so they were
not compared with Go's. Registered now, the checker found three things:
- `color.Of`, the colour's literal, was a name of the hand file's own. A struct's literal is its type's `new` in the
  companion module (spec/typevalues.md §2), as the survey writes every one, so it is `RGBA.new` now, keyed by field.
- R, G, B and A, the colour's projections, are field reads, exempt by name with the reason every field read has.
- SetRGBA answered `()`. A method with no result hands its receiver on, as `hash.Hash.Reset` does, so it answers the image.

`RGBAImage`, Go's `*image.RGBA` named apart by the module tree (below), is compared with the survey's `go/image/RGBA` by a
map in the checker (`renamed`). The coverage tool credits it under Go's name by reading the module's host set, `pub set
RGBAImage = host "*image.RGBA"`, as golibimage owed: `image`'s declared names 8 → 14.

## Set aside for hamza

**A host package's path makes it a child module.** `go/image/color` is `go/image`'s child (ADR 0025, 0166), so its RGBA may
not shadow image's (theories.md §3.4), and Go's `image.RGBA` had to be `RGBAImage`. In Go the two packages share no scope:
`image/color` is a path, not a nesting. Every image type of Go's shares its name with a colour model (`Alpha`, `Gray`,
`NRGBA`, `RGBA64` …), so the rule will rename each one. The alternative is that a host module's path places it in the tree
for finding it, without its parent's scope. That is a change to the module rule, so it is not decided here
([set-aside-2026-12-09](../../docs/set-aside-2026-12-09.md) §1).

## Paid and bought

- **Declarations**: `crypto/aes` (1 function, the constant), `crypto/cipher` (2 functions, 3 interfaces with 8 methods,
  3 specs).
- **Coverage**: 1,675 of 2,257 names in 55 packages (74.2%) → 1,693 of 2,280 in 57 (74.3%); crypto/aes 2 of 4,
  crypto/cipher 5 of 19, image 8 → 14 of 211.
- **Tooling lines**: the checker +22 (a spec skipped, `renamed`), the coverage tool +45 (`hostTypeName`), the reference
  +55, the acceptance program 82.
- **Compiler and language lines**: none. **Emission**: the image acceptance program's literal is keyed by field. No corpus
  program changes.
- **Compile time**: the cipher program builds in about 2 s on Go, as its neighbours do; not judged.
- **Rules made less general**: none. The agreement check skips a `spec`, a symbol of the logic and no name of the host's.
  Each spec's use is checked where it is read, in the program's proofs.

## Not built

- CBC and the other block modes, CFB and OFB (deprecated), the GCM constructors of another nonce or tag size and of a random
  nonce, StreamReader and StreamWriter: until a program needs them.
- A fact on a result inside a sum: NewCipher's block has the size 16, which the program learns by asking BlockSize and a
  guard, not from NewCipher (claimfacts-2026-11-29's owed claim on a variant result).
- crypto/rand, for a nonce no one chose: its Read is a source of effects, the next package for a program that encrypts.
