# The twelfth stage of Windows' declarations: a command traced, a command recorded, and who vouches for a certificate (2026-12-27)

What the last rounds refused for want of an owner can be declared since a handle is closed by what ends its kind (ADR 0306) and a struct owns what its parts own (ADR 0305). Three areas were taken, each for a tool.

## The tools

| program | what it does | what it needed |
|---|---|---|
| `examples/win/traced.oro COMMAND` | each process a command starts, each library each loads and from where, a fault nobody caught, how each ended | `WaitForDebugEvent`, refused since `DEBUG_EVENT` holds a union |
| `examples/win/recorded.oro FILE COMMAND` | runs a command on a console of its own, keeps what it writes there and shows it | a pseudoconsole's owner, and `CreateProcessA` with a list of attributes |
| `examples/win/vouched.oro CERTIFICATE [MORE...]` | who vouches for a certificate up to the root, each one's days, and what is wrong | `CertGetCertificateChain`, refused since its record holds an address, and an owner for a chain, a certificate and a store |

Each only reads the machine's state, needs no administrator, and runs on `windows` and `windows32`. `vouched` asks nothing of the network, by three flags of `CertGetCertificateChain`'s.

## What was declared, and on what

71 rows in `gauntlet/stdlib/win32/prose_twelve.tsv`, every one asked for by the generator.

- **A pseudoconsole.** `CreatePseudoConsole` gives it where `r >= 0`, `ClosePseudoConsole` takes it, `ResizePseudoConsole` and `ReleasePseudoConsole` are lent it. Its two pipe handles are lent: "the handles given during creation should be freed from this process", and the session "closes its copy of the handles" (Creating a Pseudoconsole Session). The README had this function out of rule K because it runs in the process; it is now a sentence of Microsoft's and not the rule.
- **A process on one**, by hand: `processthreadsapi.CreateProcessA_on(line, pc)` answers `(p, bad)`. The list's memory is made, given, destroyed and given back inside it, so no address reaches a program. The child is told that its standard handles are none. That it would else take this process's own is what is commonly met and was not measured.
- **Debug events**, by hand: `debugapi.WaitForDebugEvent(ms)` answers a record of numbers and `hFile`, `'none` where the event has none. The file is the program's to close, by the function's page; the event's process and thread handles are closed by Windows, so they are not answered.
- **Certificates.** A store, a certificate's context and a chain are given, lent and taken by 65 rows, one of them `MsiGetFileSignatureInformationA`'s. `CertDeleteCertificateFromStore` takes the context "even if an error is encountered". The functions that free the one before take it. The others are lent it by rule E, which is a judgement and no sentence of a page. By hand: `chain_of`, `trust`, `links` (a fold) and `validity`; `certificates` says what it takes and gives.

## What the tests hold them to

`cmd/build/win32twelve_test.go`, on both targets:
- `traced`: `cmd.exe` that starts another, both programs' paths, `ntdll.dll` and `kernel32.dll` of the right folder, the statuses 3 and 7 in their order; on `windows` a program that reads address 16.
- `recorded`: a child that finds its three handles to be consoles though the test's are pipes, 20,000 lines counted, file and output alike, status 5. The same child without a console says that two are not, so the test can fail.
- `vouched`: chains made by Go's `crypto/x509`: whole, in three files out of order, without its issuer, expired, with a broken signature, no certificate, and a root of this machine's.
- **Eight refusals**: an end left out for each of the six things given, a chain read after its end, and a chain's own certificate freed.

`emit/layout_test.go` has one line more, the spelling of a struct of one field.

The 48 programs of `examples/win` that use a module changed here compile on both targets. The prototype check found two faults in the first form of `CreateProcessA_on`: two private forms took what the SDK lets be NULL as if it could not be.

Not run: `cmd/check`, the emission of the corpus, the planted faults of other tests, `./planted` and the two tests of `./cmd/check` on comments and faults. No fault of the compiler's was planted, since none of its rules changed; what is planted is each program without its end.

## Walls

- **A computed exit status hides a leak.** An exit of status 0 owes what is held and any other is a stop that owes nothing (ADR 0302). A status that is computed is read as a stop though it may be 0. This is accepted, and with `ExitProcess(0)` it is refused:
  ```oro
  use os
  use windows/processthreadsapi
  use windows/wincrypt
  export fn main() {
      a = os.Args()
      case wincrypt.CertOpenSystemStoreA(0, "ROOT") { 'none -> (); 'some(s) -> { (e, _) = wincrypt.certificates(s, 0, fn(n, _) { n }); ignore(e); processthreadsapi.ExitProcess(len(a) mod 3) } }
  }
  ```
  Most programs of `examples/win` end by such a status. The rule is in `endsWell`, `ir/taken.go`. It is a leak at a process's end, and no wrong answer. **Mended the same day**: a status whose fact holds 0 is an end, and owes what an end owes. Of the 181 programs that end by a status one was refused, `examples/win/timed.oro`, which kept its job where the command does not start.
- **`CreateProcessA_on` could not answer CreateProcess's own `r`.** The form that carried `(p, bad, r)` out of the room of the list was refused at `CloseHandle`: "gives where that call says it did not succeed". The function now answers `'none` itself. Three smaller programs of the same shape are accepted, so the cause is not found.
- **A constant among a host call's arguments** needs the function's own declaration in scope, in order (ADR 0141), so the private forms take their constants as parameters.

## Coverage

| | before | after |
|---|---|---|
| functions drafted | 7,804 | 7,804 |
| sets drafted, records among them | 2,703, 1,313 | 2,701, 1,311 |
| functions a program may call, by hand, new | | 6 |
| the survey: structs the target declares | 1,547 | 1,555 |
| functions of the flat API callable with them | 5,567, 44.7% | 5,592, 44.9% |
| and that link | 4,827, 38.8% | 4,849, 39.0% |

The two sets are `CERT_CHAIN_PARA` and `CERT_USAGE_MATCH`, now by hand and public. `WaitForDebugEvent` and `CertGetCertificateChain` are the two functions of the SDK's that a program reaches and did not; `InitializeProcThreadAttributeList` is reached inside `CreateProcessA_on` alone.

## Paid and bought

| | |
|---|---|
| compile time | not timed, owed: the machine was not quiet |
| run time | not measured |
| code size | `traced` 18,432 bytes, `recorded` 13,312, `vouched` 29,696, on `windows` |
| proofs | every integer operation: 42 of 42, 23 of 23, 141 of 141; loops 20 of 21, 12 of 15, 54 of 55 |
| compiler, language | none |
| declarations | see the commit: the hand part of three modules, and what 71 rows of evidence say in four |
| programs, tests | 392 lines, about 300 lines |
| refusals | new: a store, a certificate, a chain or a pseudoconsole left without its end, ended twice, or read after it. A program that did not close its store is refused now |
| emitted text | not compared: the check's emission step says it. `roots` compiles and answers as Go does |
| rule made less general | none |

## Not built

- `CertVerifyCertificateChainPolicy`, so `vouched` does not say whose name a certificate is good for; the record that says a server's name holds an address. Nor is revocation asked, which would go to the network.
- An owner for `PCCRL_CONTEXT` and `PCCTL_CONTEXT`, and what `CertOpenServerOcspResponse` does with the chain it is given: it says nothing, so a chain given to it cannot be freed.
- `recorded` sends no keys, and does not follow a console that changes its size.
- `GetQueuedCompletionStatus`, still an address answered through a pointer: a job's processes are told by the debug events here.
- A debugger's other events: threads, and what a program says by `OutputDebugStringA`, are not read out.
