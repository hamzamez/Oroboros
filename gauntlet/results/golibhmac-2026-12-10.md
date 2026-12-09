# crypto/hmac's New: HMAC is a composition of its hash, written from Sum256 alone, 2026-12-10

**What it was.** crypto/hmac was 1 of 2 names. hmac.oro had set `New` aside, its first argument "a host function passed as a
value (sha256.New), which has no spelling". The decision 2A (hamza, 2026-11-28, built golibseq-2026-11-29) gave it one: a named
host function is a constant of its host type, as `bufio.ScanLines()` is a `SplitFunc`.

**The algebra** (RFC 2104, hmac.oro's header).
- **HMAC is no primitive but a composition of its hash**: HMAC_K(m) = H((K' ⊕ opad) ++ H((K' ⊕ ipad) ++ m)).
- **K'** is K padded with zeros to H's block, or H(K) so padded where K is longer than the block.
- **ipad and opad** are the bytes 0x36 and 0x5c repeated.
- **`New(H, K)` is that function as a Hash**: written m and summed, it is HMAC_K(m).

**The declarations.**
- `go/hash.Factory`, Go's `func() hash.Hash`, which has no Go name, so it is named here.
- `sha256.NewFunc()`, the constructor unapplied, a constant of it.
- `hmac.New(h ∈ Factory, key)`, whose key is copied into the pads (`copy(hm.ipad, key)`, read off
  src/crypto/internal/fips140/hmac), so it states `key' == key && key' ↦ _`.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/crypto.oro` gains `hmac`, and `cryptoReference` gains the same in Go. The program's `hmac256`
writes RFC 2104 from `sha256.Sum256` alone. Its two pads are table rules of ⊕ given to the host, which are proven byte tables
by the extension's claim (golibcbc-2026-12-09).

| law | printed |
|---|---|
| HMAC-SHA256("Jefe", "what do ya want for nothing?"), RFC 4231's test case 2, and Go's `hmac.New(sha256.New, K)` equal to it | 5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843 true |
| a 100-byte key, longer than the block: the composition at K' = Sum256(K) equal to Go's | true |

The program's 22 operations and 10 loops are all proven.

## What failed first

- **`hmac.New` and the key.** Declared with no claim on its key, the call was refused as one that may write its table
  (ADR 0191). Go's source copies the key, so the declaration says so.
- **The host check.** It knows neither `hmac.New` (the survey generates no function-valued parameter) nor `sha256.NewFunc` (a
  constructor unapplied). Each is exempted with that reason; sha256's whole-file entry takes the one exemption.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | `go/hash.Factory`, `sha256.NewFunc`, `hmac.New` |
| coverage | crypto/hmac 1 → 2 of 2 |
| rule made less general | none |

## Not built

- The other digests' constructors as values (sha1, sha512, md5, sha3): one line each, when a program needs one.
