# The thirteenth stage of Windows' declarations: who signed it, a signature beside a file, and a server's certificate judged for a name (2026-12-27)

The largest reason a function of Windows' is refused was "it holds an address, and a program has none to give", 638 of them. The commonest such record is a table: `CRYPT_INTEGER_BLOB { DWORD cbData; BYTE *pbData; }` with SAL's `_Field_size_bytes_(cbData)`. It is the pair (len(b), &b) of a table b and says no more than b does, so a program gives b and the layout writes the pair. It is what a block's record is told by, `T_told`, read the other way.

## Which group, and how it was chosen

The survey says how many functions are refused and not who calls them. So the import tables of 21,379 `.exe` and `.dll` files of 69 installed products were read once, 360 s, and only names and counts were kept. 1,815 refused functions are imported by one of them. A header's weight below is, over its functions, the products that import each, added up; a UTF-16 twin and an object's interfaces are left out.

| header | weight | functions | |
|---|---|---|---|
| `synchapi` | 1,005 | 25 | locks of the C runtime's own |
| `winuser` | 665 | 47 | windows |
| `winnt` | 397 | | the C runtime's, fibers and exception handling |
| `wingdi` | 301 | | drawing |
| **`wincrypt`** | **300** | **46** | **certificates and signatures, taken; with `wintrust` (76) 376** |
| `winbase`, `processthreadsapi`, `combaseapi` | 293, 226, 227 | | several unlike things each |
| `winspool` | 227 | 40 | printers, behind a wall that is the compiler's |
| `securitybaseapi`, `winsock2` | 196, 194 | 13, 14 | access lists; asynchronous sockets |

Of the groups one can serve by a console program, certificates and signatures is the widest: `CryptQueryObject` is imported by 26 products, `PFXImportCertStore` 23, `CertVerifyCertificateChainPolicy` 20, `CertCreateCertificateChainEngine` 18. The count is of one machine.

## The tools

| program | what it does | what it needed |
|---|---|---|
| `examples/win/signer.oro FILE...` | who signed each program: name, issuer, days, key, thumbprint | `CryptQueryObject`, `CertNameToStrA`, `CertGetPublicKeyLength`, an owner for a message |
| `examples/win/sealed.oro FILE [PACKET.pfx]` | signs a file, the signature beside it, and says whose signature is beside one and whether it is of the file | `PFXImportCertStore`, `CryptSignMessage`, `CryptVerifyDetachedMessageSignature` |
| `examples/win/serves.oro NAME CERTIFICATE [ROOTS]` | whether a client that trusts these roots alone would take a server's certificate for a name | `CertCreateCertificateChainEngine`, `CertVerifyCertificateChainPolicy` |

Each runs on `windows` and `windows32`, needs no administrator, asks nothing of the network and changes nothing of the machine's. `sealed` reads its password from the environment and has the key kept nowhere (`PKCS12_NO_PERSIST_KEY`).

`signer` checks the message's signature by the certificate in it. It does not check that the file is the one the message is of: that is `WinVerifyTrust`'s, `examples/win/signed.oro`.

## What was declared, and on what

43 rows in `prose_thirteen.tsv`, every one asked for by the generator, and 7 in `lends.tsv`.

- **`reads P`**, a claim of its own: the host reads the record at `P` and what its addresses point at, in the call, writes none of it and keeps none of it. Then `P` is a `T_given` (`gauntlet/stdlib/winhdr/given.go`), whose tables' counts are no fields. SAL's `_In_` alone does not say it: `WSARecvDisconnect` takes its record `_In_opt_` and writes the bytes it points at. The first form of the rule needed no row, and would have declared that one.
- 16 functions more are drafted, among them `CertNameToStrA`, `CertCompareCertificateName`, `CertComparePublicKeyInfo`, `CertGetPublicKeyLength`, `CryptVerifyCertificateSignature`, `CryptSignCertificate`, `CertCreateSelfSignCertificate`, `PFXIsPFXBlob`, `PFXVerifyPassword`, `PFXImportCertStore`, `CryptVerifyMessageSignature`.
- **Owners.** A message is ended by `CryptMsgClose`, an engine by `CertFreeCertificateChainEngine`, and the stores and certificates these functions answer by the ends they had.
- **By hand**, in `wincrypt.oro`: `subject`, `issuer`, `public_key`, `encoded` of a certificate; `CryptQueryObject_file`; `sign_beside` and `signer_beside`; `chain_for`, a chain asked for one use; `serves`; `by_roots`, whose chain and engine are ended inside.

## What the tests hold them to

`cmd/build/win32thirteen_test.go`, on both targets:
- `signer`: `explorer.exe`'s signer read out of the file by Go's `debug/pe` and `encoding/asn1`; a byte of the signature changed; a program with none; no file.
- `sealed`: Go finds each signature right by the packet's certificate, over 0, 1 and 1,200,000 bytes; the file changed after; another password; and no key left in the user's containers. `openssl cms -verify` took one too, by hand.
- `serves`: ten answers over certificates Go made: a name, its capitals, a `*` of one label and not of two or none, another root, this machine's roots, an issuer missing, expired, a client's certificate.
- **Eleven refusals**: nine ends left out, a message closed twice, and a chain freed by who is lent it.

`TestWhatADraftDoesNotSay` has four cases more, three planted by the row taken away. `TestWin32sDraftsAreClangs` found one fault: the policy of `CertVerifyCertificateChainPolicy` was declared a number, and it is an address.

**What failed first in `serves`**: a client's certificate was accepted for a server. The policy does not look at the use; the chain has to be asked for one, so `chain_for` was written.

Not run: `cmd/check`, the emission of the corpus, the planted faults of other tests.

## Walls

- **A leak the compiler accepts.** Where a call is given a segment, the declaration's variant moves the places of its arguments, and not those of what it gives (`OutNew`, `OutWhen`; `emit/segment.go`, lines 155 and 319). The claim that a handle is given then falls on another argument. This is accepted and its queue is never closed; with `b` for `b[2:8]` it is refused, as it should be:
  ```oro
  use windows/http
  fn seven(b ∈ Array(0..255)) where len(b) == 8 && b[7] == 0 && b[6] == 0 {
      (q, r) = http.HttpCreateRequestQueue(record { HttpApiMajorVersion : 2, HttpApiMinorVersion : 0 }, b[2:8], 'none, 0)
      ()
  }
  export fn main() { seven(array { 0 : _ ∈ 0..7 }) }
  ```
  Its other face is a right declaration refused, where the place it moves to is a number's: `CryptQueryObject_file` with the three numbers it also writes, so they are given NULL. It is every function that takes a table before a handle it gives in a cell, `CryptVerifyMessageSignature` and `signer_beside`'s among them.
- **168 functions of printers** are refused for the name of their library alone, `winspool.drv`: `ADR 0169` has a library end in `.dll`, and `emit/importlib.go`, line 232, writes `LIBRARY %s.dll`. Its smallest program is `OpenPrinterA`'s declaration. 40 of them are what installed programs import and cannot be had here. It is the cheapest group next.
- **Whether an engine keeps its stores** no page says, so a store given to `CertCreateCertificateChainEngine` cannot be closed after. `by_roots` ends the engine first and needs no answer.
- **A loop not proven to end**, `each` of `serves` and of `vouched`, which goes from one PEM block of a file to the next. It goes on by a definition's claim, and what else it carries is no count:
  ```oro
  use os
  use result
  use win/print
  fn find(b ∈ Array(0..255), i ∈ Nat) (r ∈ Nat) where i <= len(b) ensure i <= r && r <= len(b) {
      loop k = i { k >= len(b) -> len(b); b[k] == 7 -> k; else -> again(k + 1) }
  }
  fn last(b ∈ Array(0..255)) {
      loop i = find(b, 0), n = 0 {
          i >= len(b) -> n
          else -> { j = i + 25; again(if j >= len(b) { len(b) } else { find(b, j) }, i) }
      }
  }
  export fn main() { a = os.Args(); case os.ReadFile(if len(a) > 0 { a[0] } else { "" }) { result.'ok(b) -> ignore(print.print_str(decimal(last(b)))); result.'err(_) -> () } }
  ```
  With `n + 1` for the last `i` it is proven, so the claim is enough, and it seems to be asked only where a count has to be bounded. That reading is not checked in the prover.

## Coverage

| | before | after |
|---|---|---|
| functions drafted | 7,804 | 7,820 |
| sets drafted, records among them | 2,701, 1,311 | 2,705, 1,315 |
| refused for an address a program has not | 638 | 620 |
| the survey: structs the target declares | 1,555 | 1,570 |
| functions of the flat API callable with them, and that link | 5,592, 4,849 | the same |

The survey's model counts a pointer to a declared struct callable already, so what is new here it had said before it was so.

## Paid and bought

| | |
|---|---|
| compile time | not timed, owed: the machine was not quiet |
| run time | not measured |
| code size | `signer` 27,136 bytes, `sealed` 22,528, `serves` 22,016, on `windows` |
| proofs | every integer operation: 111 of 111, 127 of 127, 171 of 171; loops 35 of 35, 22 of 22, 49 of 51 |
| compiler, language | none |
| generator | 123 lines |
| declarations | `wincrypt.oro` alone: 154 lines more, 25 fewer |
| programs, tests | 305 lines, 361 lines |
| refusals | new: a message, an engine, or a store or certificate these functions answer, left without its end |
| emitted text | not compared. The four programs of `examples/win` that used `wincrypt`, `oid`, `roots`, `spelled` and `vouched`, are accepted on both targets |
| rule made less general | none |

## Not built

- What waits for a `reads` row, 13 functions the ungated rule showed, `CryptXmlOpenToDecode`, `CimCreateFile`, `WSAConnect`'s and their like: their pages are not read. `WsCreateHeap`'s count of properties would be wrong without one.
- `CertFindExtension`, `CertGetIntendedKeyUsage`, `CertVerifyTimeValidity`: they take a record inside a certificate's context, whose address a program does not hold.
- `WTHelperProvDataFromStateData` and its like, 25 products: they answer addresses inside `WinVerifyTrust`'s state.
- A signature's time stamp, a second signer, a certificate's chain in what `sealed` writes, and whether one was revoked, which would go to the network.

## After it: a library whose file is no `.dll`

The first of the walls was one rule, that a library's file is its name and `.dll`. Windows' loader has its own: `.dll` is added to a name that has no extension. A `lib` is now read so (`emit.DLLFile`), said in one place where five wrote it. `winspool.drv` is the printers', `bthprops.cpl` Bluetooth's windows, and `windows.networking`, the one declared name with a dot, is written whole. A program that calls `ClosePrinter` is built and run on both triples, and its import is `winspool.drv`'s (`TestALibrarysFileIsNamed`, with the fault that adds `.dll` to every name).

7,887 functions are drafted, 67 more. Clang agrees with each, and each is held to its evidence. What ends a printer's handle is not said yet, so a program that forgets `ClosePrinter` is accepted until a person reads its page.
