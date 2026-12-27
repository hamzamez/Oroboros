# The fourteenth stage: printers, and what ends them

2026-12-27, branch `win-decl-4`. The printers' functions were drafted that morning, and nothing said what ends a printer's handle, so a program that opened one and never closed it was accepted. It is refused now. Beside it: the three numbers `CryptQueryObject` writes, the 13 functions that waited for a `reads` row, what Windows reads of a certificate's own record, and one group more, the SIDs a program makes.

## The programs

| program | what it does |
|---|---|
| `examples/win/printers.oro [NAME...]` | the printers a person has: driver, port, state, and what waits in each queue. It reads, and prints, adds and changes nothing |
| `examples/win/belongs.oro` | which of this machine's own groups the process acts for; its status says whether it is an administrator's |
| `examples/win/signer.oro FILE...` | says now whether the signer's certificate is good today, what its key is for and the identifier it is known by, and takes a catalog or a signature in a file of its own, in bytes or in base64 |

Each runs on `windows` and `windows32`, with no administrator's rights. No function that opens a window is called.

## What ends what

96 rows in `prose_kinds.tsv` and 17 in `prose_fourteen.tsv`, each asked for by the generator.

| a kind | given by | ended by | |
|---|---|---|---|
| `winspool.PRINTER` | `OpenPrinterA`, `OpenPrinter2W`, `ConnectToPrinterDlg` | `ClosePrinter` | |
| `winspool.PRINTERCHANGE` | `FindFirstPrinterChangeNotification` | `FindClosePrinterChangeNotification` | can be waited for; holds its printer |
| `winspool.SPOOLFILE` | `GetSpoolFileHandle` | `CloseSpoolFileHandle` | holds its printer |
| `securitybaseapi.MADESID` | `AllocateAndInitializeSid` | `FreeSid` | is a `PSID` |

**A sentence of a page**: what gives and what ends each of the four, but for the one below; whose handle each function takes; that `DeletePrinter` does not close the handle; that a watch is signalled; `INVALID_HANDLE_VALUE` for the two that answer it; that `OpenPrinter2A` is not implemented; that `WsCreateHeap`'s properties are NULL and 0 of them; that `WSAConnect`'s group quality is NULL.

**My reading**, and each such row says so:
- that a function is `lent` the printer for the call and no longer. No page says it. It is rule E of the README: a page that names the end says how long the handle is good.
- that `ConnectToPrinterDlg`'s printer is ended by `ClosePrinter`: its page names no end.
- the printer of `WaitForPrinterChange`, `PrinterMessageBoxA`, `DeleteJobNamedProperty` and `winsplp`'s `DevQueryPrint`, by the header's name for the parameter; the last has no page.
- that a watch and a spool file hold their printer. Their pages have it closed after them, and do not say what the other order does.
- the four `reads` rows: that the host only reads the record and keeps nothing of it, by what each function is for.

**The DLL**: 73 functions are in both `winspool.drv` and `spoolss.dll`. `winspool.drv` was chosen (`dlls.txt`), since it is what the SDK's `winspool.lib` imports; the other is the spooler's own side.

## Two declarations that were wrong

Both were drafted, and accepted a program that was not right.
- **`GetCorePrinterDriversA`** took a `String` for a list of texts that ends with two zeros. A `String` is given with one, so Windows would have read past it. It is left out, and so is the W form.
- **`WSAConnect` and `WSAJoinLeaf`** answered `lpCalleeData`, a record with an address in it, by SAL's `_Out_`. Their pages have the caller say in it, before the call, where the bytes go and how many. The cell it was read from was not set, so Windows would have written where it pointed. It is NULL now, which the pages say is for no data wanted, and TCP has none. No other function answers a `WSABUF`; records of other names that a caller has to fill first were not looked for.

## The 13 that waited

| | |
|---|---|
| declared, `reads P` | `CryptImportPublicKeyInfo`, `CryptImportPublicKeyInfoEx`, `CryptVerifyMessageSignatureWithKey`, `CryptGetKeyIdentifierProperty`, which owes that it is not asked to make a block of its own |
| mended, no record | `WSAConnect`, `WSAJoinLeaf`, `WsCreateHeap` |
| left as they were | `CryptXmlOpenToDecode`, `CryptXmlOpenToEncode`: the page does not say whether the text is read after the call; `CimCreateFile`: nor whether its three addresses may be NULL; `CertFindSubjectInSortedCTL`: nor where its answer lies; `CryptSetKeyIdentifierProperty`: it takes an address whose meaning a number says; `WSASendDisconnect`: the page has the bytes kept; `WSAGetQOSByName`: its record is written |

`valid_at`, `key_usage` and `extension` of `wincrypt.oro` are `CertVerifyTimeValidity`, `CertGetIntendedKeyUsage` and `CertFindExtension`, asked where the record lies while the context is lent, as `validity` does.

## Item 5, the next group

By the thirteenth stage's measure `securitybaseapi` was next, 196 over 13 functions, that a console program can serve. `FreeSid`; `sid`, the bytes of a SID, which say what `GetSidSubAuthorityCount`, `GetSidSubAuthority` and `GetSidIdentifierAuthority` answer addresses of; and `dacl`, the entries of the list in a descriptor, `GetSecurityDescriptorDacl`. `SetPrivateObjectSecurity`, `InitializeSid` and the functions that add an entry for a kind of object are not done.

## What the tests hold them to

`cmd/build/win32fourteen_test.go`, on both targets:
- the printers told are the registry's, by driver and port, and a name there is none of is said to be none;
- **eleven programs over a printer, a watch and a spool file**: three accepted, and eight refused each by what it did, forgotten, closed twice, given to `CloseHandle` or to `FindCloseChangeNotification`, or closed after its printer. `printers.oro` without its `ClosePrinter` is refused, and `belongs.oro` in three ways;
- the three numbers against a call of Go's, of a signed program and of a file that is not;
- what a key is for, the days and an extension, of three certificates Go made, one with uses in both bytes;
- the groups against Go's call of `CheckTokenMembership`; and the entries of three descriptors.

`TestWhatADraftDoesNotSay` has five cases more, each planted by a row taken away. `TestAPrintersRowsAreAsLongAsTheyAre` holds the two row lengths that `winspool.oro` states to the layouts, which clang holds to the SDK. `TestWhoSignedAProgramIsSaid` reads the line that `signer` has more.

## What failed first

- `printers.oro` asked why a call had failed before it looked at the handle, and was refused: a path on which the call did not succeed has nothing to give up (ADR 0306). It tests the answer first now.
- `CryptQueryObject` was to say whether a file is the message or holds it. Asked for either, Windows says that it holds it, of a catalog too, and of the one asked alone it says the other. The declaration's comment says so, and `signer` uses the third number instead.
- `CertFindExtension` was declared to answer a number, and clang and the prototypes refused it.
- The test of prototypes compared a declaration's DLL with the name of the import library, which are one name for every library but this one. It reads the DLL from the evidence now.
- `WsCreateHeap` lost its properties, and `examples/win/wellformed.oro`, which gave it NULL for them, no longer compiled. A search for the names that changed found it, and no test that had been run had. It has one argument fewer.
- `TestWin32sEvidenceIsTheSDKs` found a row that had been stale before this stage: `RouterFreeBidiResponseContainer` is exported by a number alone, and its row named a DLL.

One test fails, in `planted`, and by nothing written here: `beside_test.go` says that `emit.TestEveryPlaceOfAPrimIsMoved` runs beside others and touches what is the process's. No file of `emit` is changed here.

## Walls

- **A right program refused.** Where a function takes a handle and answers one, the answer counts as a part of what was taken, and the test for its failure value reads it, so that no program can call it. `FreeSid` answers NULL, or the SID where it did not free it. Declared so, this is refused, "read after `FreeSid`, which takes it", whether or not the condition on what was given is there:
  ```oro
  // pub fn FreeSid(pSid ∈ MADESID) (r ∈ Option(winnt.PSID)) where pSid ↦ _ { host expr call FreeSid stdcall lib "advapi32" niche NULL }
  use windows/securitybaseapi
  export fn main() {
      (made, ok) = securitybaseapi.AllocateAndInitializeSid(record { Value : array { 0, 0, 0, 0, 0, 5 } }, 2, 32, 544, 0, 0, 0, 0, 0, 0)
      if ok == 0 { () } else { case made { 'none -> (); 'some(s) -> ignore(securitybaseapi.FreeSid(s)) } }
  }
  ```
  A print put in `ir/taken.go` and taken out again showed the statement: `#niche:…FreeSid…` of the answer, which `makes` had marked a part. So `FreeSid` here has a private declaration that answers the address, and gives a program nothing. No page asks a program to read that answer.
- **Which fields of a printer to watch**, `FindFirstPrinterChangeNotification`'s fourth parameter, is a record that holds a table of records. It is given NULL, and the filter has to say something.
- No wrong acceptance of the compiler's was found.

## Coverage

| | before | after |
|---|---|---|
| functions drafted | 7,887 | 7,907 |
| records drafted | 1,322 | 1,321 |
| kinds of handle with an end of their own | 120 | 124 |

## Paid and bought

| | |
|---|---|
| compile time, run time | not measured, owed: a check was running on the machine |
| code size | `printers` 39,936 bytes, `signer` 31,744 for 27,136, `belongs` 12,288, on `windows` |
| proofs | every one: `printers` 355 of 355 operations and 93 of 93 loops, `signer` 119 and 33, `belongs` 39 and 9 |
| compiler, language, generator | none |
| declarations | 262 lines more and 78 fewer, of them about 160 by hand |
| programs, tests | 141 lines; 437 lines |
| refusals | new: a printer, a watch, a spool file or a SID left without its end, or ended by another's; the printer closed before what holds it; `AllocateAndInitializeSid` of no part or of more than 8 |
| emitted text | not compared. By a search of the names two programs of the corpus call what changed, `signer` and `wellformed`, whose `WsCreateHeap` lost an argument that was always NULL; two programs are new to the baseline |
| rule made less general | none |

## Not run, not built

- **A job in a queue was never read.** There was none on this machine, and none may be sent. `jobs` is held by its record's layout, by clang, and by an empty queue alone.
- `cmd/check`, the emission of the corpus, and the planted faults of other tests.
- `CommitSpoolData`; which fields of a printer changed; the texts and bytes given to `winspool`'s functions, which `lends.tsv` does not settle.
