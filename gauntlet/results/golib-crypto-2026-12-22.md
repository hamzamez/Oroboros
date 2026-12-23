# Go's crypto packages, declared (2026-12-22)

One of eight workers on Go's standard library, on the branch `lib-crypto` from `960fb9ad`. Go is 1.27.5, windows/amd64. Twenty packages were given,
and each was begun and passed over once. The names are counted by `gauntlet/stdlib/coverage.go`, which counts functions, methods, types, constants and variables and not
the fields of a struct. The seven new packages were added to its list in a copy, since the list is not this branch's to change.

## The packages

| package | names | before | now | what is left |
|---|---|---|---|---|
| crypto | 37 | 8 | 37 | nothing; RegisterHash of a package's own constructor, not of a program's function |
| crypto/aes | 4 | 2 | 4 | nothing |
| crypto/cipher | 19 | 8 | 19 | nothing |
| crypto/rand | 5 | 3 | 5 | nothing |
| crypto/rsa | 34 | 12 | 34 | nothing |
| crypto/ecdsa | 29 | 11 | 29 | nothing |
| crypto/ed25519 | 18 | 10 | 18 | nothing |
| crypto/ecdh | 16 | 12 | 16 | nothing |
| crypto/elliptic | 17 | 6 | 17 | a program's own CurveParams literal |
| crypto/sha3 | 32 | 25 | 31 | SHA3.Clone waits for hash.Cloner |
| crypto/mlkem | 28 | 26 | 28 | nothing |
| crypto/mldsa | 31 | new | 31 | nothing |
| crypto/hpke | 34 | new | 34 | nothing |
| crypto/des | 5 | 3 | 5 | nothing |
| crypto/rc4 | 6 | 4 | 6 | nothing |
| crypto/dsa | 13 | new | 13 | nothing |
| crypto/fips140 | 4 | new | 4 | nothing |
| crypto/x509 | 153 | new | 148 | one wall, two that wait for encoding/asn1, two left (below) |
| crypto/x509/pkix | 15 | new | 15 | nothing the tool counts; ten fields wait for encoding/asn1 |
| crypto/tls | 168 | new | 153 | fifteen that wait for net and context |

The tool says less of four: it counts a constant spelled with digits after `_` (`SHA3_224`, ten in crypto) as missing, which a program reads all the same; an integer type written as its numbers
(x509's KeyUsage, tls's ClientAuthType, dsa's ParameterSizes, ten in all) as missing too, where the numbers and their names are declared; and pkix's `FillFromRDNSequence`, which is
declared as `filled`, since its receiver is a value where Go's is a pointer. With them read as declared, the table's figures follow.

## The programs

Ten, 1,031 lines, each compared with what Go itself computes, keys and certificates made in the test's temporary directory. The times are one run of each
test, its compile and Go's build of the program included, beside other workers' runs.

| program | what it is | needs | test |
|---|---|---|---|
| `examples/crypto/dgst.oro` | a file signed and verified with a key of any scheme | crypto, rsa, ecdsa, ed25519, mldsa, x509 | 1.86 s |
| `examples/crypto/mkcert.oro` | an authority of one's own and its certificates | x509, pkix, elliptic, rand | 1.30 s |
| `examples/crypto/seal.oro` | a file under AES-256-GCM, a random nonce each | aes, cipher, rand | 0.99 s |
| `examples/crypto/oldenc.oro` | files of old ciphers read: DES, 3DES, AES in four modes, RC4 | des, rc4, aes, cipher | 2.30 s |
| `examples/crypto/letter.oro` | a letter one person can open, X25519 and ML-KEM-768 | hpke | 1.01 s |
| `examples/crypto/sha3log.oro` | a digest put down and taken up again | sha3 | 0.78 s |
| `examples/crypto/etag.oro` | a store's MD5 name for a file, under FIPS 140's enforcement | fips140 | 0.88 s |
| `examples/crypto/dsaverify.oro` | an old DSA signature checked | dsa | 0.82 s |
| `examples/crypto/ecpub.oro` | a point's coordinates made a public key | elliptic, ecdsa, x509 | 1.56 s |
| `examples/net/tlscat.oro` | a request over TLS, and what the two sides agreed on | tls, x509 | 1.29 s |

tlscat's server is Go's, on 127.0.0.1, under an authority the test makes. A server of another authority, or for another name, is refused before a byte is sent. The 32 bytes
that bind the connection are the same on both sides under TLS 1.2 and 1.3.

## What failed first

1. **Fields said to be new memory.** The first declarations of x509 and pkix said `r ↦ _` of every table read off a struct's field. It is a view of the object's memory, and the
   claim is false. All were taken out, and `rsa.PrivateKey.Primes`'s, which was there before this branch. `ed25519.Sign`, `NewKeyFromSeed`, sha3's six sums and tls's two lists of suites are made at each
   call in Go's source, and now say so. hpke's private key answers its own seed (`pq.go`), and says nothing.
2. **`sha3.AppendBinary` was pure over a frozen table**, and is linear now. The same form in `time.oro` gives a wrong answer (below).
3. **A template with an import its text does not name.** tlscat reads `cert.Subject`, and Go refused the program, "imported and not used". 463 imports of these files named no
   package and are gone. Every template of the twenty files was then compiled as a function over its declared sets: three were wrong, hpke's `KEM.ID`,
   `KDF.ID` and `AEAD.ID`, a uint16 where an int was said. Three templates over a family or `Any` the script could not read, and a host's array is read by it as an error, which the compiler takes as a table.
4. **What tls's file first said of a cut connection was false.** I had written that a connection cut without its end is an error. The test's server closed the socket under the
   connection, and the program read a whole answer and status 0. Go answers `io.EOF` of a stream cut between two records, and its source says why. The file and the program now say so.
5. **An empty context is not no context.** Under TLS 1.2, `ExportKeyingMaterial(label, nil, 32)` and `(label, []byte{}, 32)` differ, and a table of the language is never nil. The file says it.
6. **`Hash.Available` was pure**, and cannot be with RegisterHash declared, since its answer changes. Its true is a fact and its false none.

## Walls

**A function the host keeps.** Eleven names: tls.Config's `Time`, `GetCertificate`, `GetClientCertificate`, `GetConfigForClient`, `VerifyPeerCertificate`, `VerifyConnection`,
`UnwrapSession`, `WrapSession`, `EncryptedClientHelloRejectionVerify`, `GetEncryptedClientHelloKeys`, and `x509.CertPool.AddCertWithConstraint`. A declared callback is a λ lent to its call (ADR 0143), and a
declaration has no word for one kept: `kept` in a header is refused, "a claim's marker is `ordered` or `calls K`, not "kept"". **Nothing else refuses it.** With `Time` declared by hand as an ordinary
callback, in a scratch copy, a program was built, Go's own compiler included (it was not run), though the λ outlives the call the compiler reasoned about. A λ that captures nothing is harmless; one that writes a cell or reads a lent buffer is not. So
these are kept out by the person who declares, and by no check. `crypto.RegisterHash` was the twelfth: a program's λ is refused,

> the λ calls `go/crypto/sha3`.New256, an effect, and its host does not promise the order or the number of its calls (`go/crypto`.`RegisterHash~f` is not `ordered`)

and a package's own constructor, `sha256.NewFunc()`, is a value and is taken. The documents: `docs/callbacks-tier1-research.md`, ADR 0143, and CLAUDE.md's "a function the host keeps beyond the call (the survey's A)".

**A value of a host interface made by the program.** A `crypto.Signer`, `Decrypter`, `Encapsulator` or `tls.ClientSessionCache` of the program's own. The interfaces and their methods are declared, and every key of Go's is one; a
program has no form that makes one, so there is no text to give the compiler and no refusal to quote.

**A map from the host's strings.** `tls.Config.NameToCertificate`, deprecated:

> a map's key is an integer or a string, and this one's is go.bytestring: a lookup needs a dictionary whose equality is the key's on every target, built for the two alone (maps.md §2, ADR 0189)

## What waits for another package

- **net**: tls's Client, Server, Listen, NewListener, DialWithDialer, Dialer and its two methods, Conn's NetConn, LocalAddr and RemoteAddr; the fields ClientHelloInfo.Conn, QUICConfig.ClientHelloInfoConn,
  RecordHeaderError.Conn; the axiom that a Conn is a net.Conn; x509's Certificate.IPAddresses, PermittedIPRanges, ExcludedIPRanges and CertificateRequest.IPAddresses.
- **context**: Conn.HandshakeContext, the Contexts of ClientHelloInfo and CertificateRequestInfo, and QUICConn.Start. Without Start the QUIC functions here do nothing a program could see.
- **encoding/asn1**: OIDFromASN1OID, OID.EqualASN1OID; Certificate's UnhandledCriticalExtensions, UnknownExtKeyUsage and PolicyIdentifiers; pkix's Id, Type, Algorithm, Parameters, BitString and Raw fields.
- **hash.Cloner**, which `targets/go/hash.oro` lacks: sha3's SHA3.Clone.

Left undone and no wall: x509's OID.UnmarshalBinary and OID.UnmarshalText, on a pointer to an OID, and literals of x509's error types.

## Faults found, and not this branch's to correct

1. **A wrong answer.** `targets/go/time.oro` says `Time.AppendText` and `AppendBinary` are pure over a frozen `b`. Go's append writes in the room after the table, so two appends to one table share memory:

   ```oro
   (t, e) = io.ReadAll(gos.Stdin())
   a = Time.AppendText(Time.UTC(time.Unix(0, 0)), t)
   b = Time.AppendText(Time.UTC(time.Unix(1000000000, 0)), t)
   ```

   With the input `at `, `a` and `b` both read `at 2001-09-09T01:46:40Z`. The answer is `linear`, as sha3's is now.
2. A callback kept by the host compiles where somebody declares it, as above.
3. A graph of host tables loses the length of its entries: `array { k, k }` with `len(k) == 32` known does not prove `∀ i ∈ 0..len(keys)-1 : len(keys[i]) == 32`, where the rule `array { k : i ∈ 0..1 }` does.
4. In a callback's λ, the length of a captured buffer is lost: `b[16*k+i] := …` is refused though the buffer's length is known outside.
5. (Built since, [arms](arms-2026-12-23.md).) `if q < len(d) { d[0:q] } else { d }`, with `d` a host's table of fixed length, is refused with "one arm of a choice gives a table and another a table: no set holds both", which says nothing to the reader.
6. (Mended since: the declaration says it, and three programs copy no more.) `encoding/pem`'s `Block.ref` lacks `ensure b' == b`, so a program that writes a block copies its bytes first.
7. `SHAKE.Write` after a `Read` panics in Go, and no `where` can say it: it is an order of calls.
8. `coverage.go` reads `SHA3_224` as missing.

## Paid and bought

20 files of declarations changed or new, about 1,800 lines added; ten programs, 1,031 lines; seven files of tests and one of rows. No line of the compiler or the language, no emitted text of a program that was there, as far as
the acceptance programs of these packages show: the emission step was not run, which is the merge's. Compile time and speed against Go were not measured; the programs' work is the host's functions.

## What was run

`TestHandDeclarationsAgreeWithTheHost`, whole, `TestEveryHandModuleIsListed` and `TestTheHandLayerIsNearerThanTheGenerated`; the ten programs' tests, and `TestSig` and `TestTotp`, which use these packages; the acceptance programs cipher, crypto, des,
ecdh, ecdsa, ed25519, mlkem, pem, rc4 and rsa. dsa's making of parameters, key and signature, tls's ticket keys and `RegisterHash` were run by hand in scratch programs and are in no test. **Declared, compiled by Go
and never run by a program**: most of tls's Config, the session states, QUIC, and x509's revocation lists where mkcert does not make one.
