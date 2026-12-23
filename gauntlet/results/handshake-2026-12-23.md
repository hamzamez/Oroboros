# What a handshake asks a program, a format of a program's own, and ASN.1's identifiers

2026-12-23. The declarations [callbackanswers](callbackanswers-2026-12-23.md) made possible, a function of the program's that answers a value or an error, and those that waited for `encoding/asn1`, which is declared since [golib2](golib2-2026-12-23.md).

| program | what it needed |
|---|---|
| [vhost](../../examples/net/vhost.oro): several sites on one address, each name with its certificate, read when a client asks for the name, and its files | `tls.Config`'s `GetCertificate` |
| [topng](../../examples/image/topng.oro): any picture as a PNG, a PPM among them, which Go does not read | `image.RegisterFormat`, `image.Config.of` |
| [exts](../../examples/crypto/exts.oro): a certificate's extensions, status 1 for a critical one Go did not read | `pkix.Extension.Id`, `Certificate.UnhandledCriticalExtensions` |

With them, by the same reading of Go's source: `GetClientCertificate`, `GetConfigForClient`, `GetEncryptedClientHelloKeys` and `WrapSession`; `Request.GetBody`; and the fields and literals over `ObjectIdentifier`, `RawValue` and `BitString` in `pkix` and `x509`.
8,979 of the 9,429 names.

## Not declared, and why

- `tls.Config.UnwrapSession` answers a state, an error, or *neither*, `(nil, nil)`: three cases, where a program's function gives two.
- `json.MarshalFunc` was declared, and its first program failed: Go does not let one answer "not mine" (`ErrUnsupported`), so at `any`, the one type it can be declared at, it would have to write every value there is. `MarshalToFunc` may, and is declared.

## Found: an index proven inside its table is not known to be inside the word

```oro
out[p] := b[at + 3 * p]        // refused: "an index is [0, 9223372049739677692]"
```

with `at <= len(b)` and `at + 3 * p < len(b)` both proven. What decides the index's representation is its interval, and its interval is the sum of two; that the prover showed the sum below `len(b)`, and so inside the word, is not
read. By the algebra it is one fact: b's domain is `[0, len(b))`, a part of the word, and an index proven in it is in it. It holds *where the index is asked*, and the sum may be made before the guard that proves it, so the fact is the sum's only where every
path from the sum reaches the index. Topng walks `q` by 3 and is accepted as it is; the finding joins [not-built](../../docs/decisions/not-built.md).

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text | none for a program that uses none of them: declarations alone |
| proofs | three programs, all their operations inside the word and all their loops ending |
| compiler lines | none |
| rule made less general | none |

`TestVhostServesEachNameItsOwn` asks real handshakes: two names, a name there is no site of, a `Host` of another site's, a certificate renewed while it serves. `TestTopngReadsAPPM`, `TestExtsNamesEachExtension`, `TestPkixValuesAreMadeAndRead`, and a request's body asked again in
`TestFunctionsThatMayFailAreGivenToGo`. Each declaration is checked against Go's source by `TestHandDeclarationsAgreeWithTheHost`.
