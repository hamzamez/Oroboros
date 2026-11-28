# golib-crypto: the digests, subtle, hmac's Equal, maphash

2026-11-28. The Go library's tenth batch, by the method of [golib](golib-2026-11-28.md). Time limit:
the batch, met.

## What was declared

| package | names | declared |
|---|---:|---:|
| `crypto/md5`, `sha1`, `sha256`, `sha512` | 4, 4, 7, 13 | all |
| `crypto/sha3` | 32 | 25 |
| `crypto/subtle` | 8 | 7 |
| `crypto/hmac` | 2 | 1 |
| `hash/maphash` | 20 | 14 |

**The algebra.**
- **A digest is a function h : B* → B^k**, and its Hash is the monoid action that computes it
  (hash.oro), so a stream written in chunks sums as the one-shot digest. The program checks that
  for all six of the SHA-2 and older Hashes.
- **Sum's result is Go's array [k]byte, B^k ⊂ B*.** It is declared as its slice, a table of length k
  exactly: the template `func(a [k]byte) []byte { return a[:] }(sha256.Sum256(…))` and the claim
  `ensure len(r) == k`.
- **SHAKE is an extendable output**: SumSHAKE(d, n) is a prefix of SumSHAKE(d, m) for n ≤ m.
- **subtle's functions are ordinary functions computed in data-independent time**, a property no
  declaration states. Two of them have documented domains, stated as `where`s: ConstantTimeSelect's
  v ∈ {0, 1}, and ConstantTimeLessOrEq's [0, 2³¹ − 1]. XORBytes is the group (ℤ/2)⁸ letter by
  letter, an involution.
- **maphash** picks one function h_s per seed: pure for a fixed seed, randomized across seeds.

Not declared:
- **hmac.New and subtle.WithDataIndependentTiming**: each takes a function as a value (§4.2 of the
  assessment).
- **maphash's Comparable family**: type parameters.
- **The Clones**: a hash.Cloner.

## What failed first

- **`maphash.Hash` below `go/hash`**, whose Hash is the interface, is shadowing, which theories.md
  §3.4 refuses. The type is `MapHash` here; its methods keep Go's name in the module `Hash`.
- **Two edges are not declared, and are owed.** The first is SHA3 ⊆ hash.Hash: the view check
  compares Reset's result, which for a statement is the receiver handed on, so SHA3 here and the
  interface there. The second is MapHash ⊆ Hash64: the view reads a type's methods from the module
  named like it, and they are under Go's name. **A finding for the view check**, which lives in the
  compiler (emit/companion.go) and is not changed here.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `targets/go/crypto/` seven files, `hash/maphash.oro` |
| programs | `acceptance/crypto.oro`; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 41 packages, 1,403 names, 1,194 declared, 85.1% |
| owed | the two edges and the view check's statement result; hmac.New with a host function as a value |
