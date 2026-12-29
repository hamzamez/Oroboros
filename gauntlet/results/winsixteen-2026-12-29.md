# The sixteenth stage: what 106 functions' pages say

2026-12-29, branch `winmore`. 106 functions more are drafted from the Windows SDK's headers, 8,134 for 8,028, each by what its own page says plainly and its header does not. No program was written and no function was called: a declaration here is held to its header and to its page.

## The count

The generator's own report, before. A function is under the first reason met.

| left out | functions | after |
|---|---|---|
| the UTF-16 form of a function whose A form is declared | 1,490 | 1,523 |
| a pointer whose direction the header does not say | 643 | 597 |
| a record that holds an address | 618 | 618 |
| a COM interface | 529 | 529 |
| an address answered through a pointer | 528 | 501 |
| only x86_64 has it | 397 | 397 |
| a pointer to what the header does not say | 315 | 309 |
| said IN or OUT, and not that it is one | 293 | 242 |
| given a function | 261 | 261 |
| it answers an address | 177 | 177 |
| a record that holds a union | 133 | 133 |
| a record that differs between the two members | 120 | 120 |
| a table of something no set says | 117 | 117 |
| a count written as C computes it | 88 | 85 |

139 functions left the lower rows: the 106 below, and 33 UTF-16 forms, which the first row has now that their A form is declared.

Members of each large group were read before the count was trusted. Many of the 643 are drivers' and host adapters' functions, whose pages say no more than the header. Of the 177 about 50 answer an address inside the program's own text, `StrChrA`'s, for which there is no word.

**The 117 functions that answer a `HANDLE` were done already**, on 2026-12-26 by the ninth stage: 442 rows `niche NULL`, and three left out because nobody says (`dciman`, `rpcdcep`, `winsplp`). The line of not-built.md is behind.

## What was added

| header | functions | said by the page |
|---|---|---|
| `tapi` | 29 | which way each pointer goes, how long a table is, what is ignored |
| `iscsidsc` | 27 | one or a table, and whose count: bytes, characters or elements |
| `mprapi` | 15 | a size in bytes, and `MprAdminBufferFree`, `MprAdminMIBBufferFree` or `MprConfigBufferFree` |
| `eappapis` | 4 | `EapHostPeerFreeEapError`, and that the address is NULL before the call |
| `esent`, `mrmresourceindexer`, `resapi` | 3 each | `JetFreeBuffer`; `MrmFreeMemory`; characters of a buffer |
| `clfsw32`, `wcmapi`, `winppi`, `wlanapi` | 2 each | bytes; `WcmFreeMemory`; what may be NULL; `WlanFreeMemory` |
| 14 others | 1 each | |

By the reason they had been left out for: 36 a pointer's direction, 32 IN or OUT, 23 an address answered through a pointer, 6 a pointer to what is not said, 9 a length. The rows are in `gauntlet/stdlib/win32/prose_sixteen.tsv`, each with its page's words.

Three are narrower than the host's:

- `lineOpen` is not given `LINEMAPPER`, nor an option from `LINEOPENOPTION_PROXY` up: with those it reads `lpCallParams`, which it is given as NULL.
- `LoginIScsiTargetA` is given no table of mappings: how many one holds is not said.
- `MprAdminUserGetInfo` and its other are given 262 bytes at each level, `RAS_USER_1`'s, where level 0 needs 260 (both held by clang on the two triples).

## What failed first

- **`lineOpen` with what it answers *given***, so that a program must close it. `TestEveryCallbackMarkerIsItsHostsSentence` refused it: `HLINE` and `HPHONE` are numbers here, and a number is owned only when it is of a kind (ADR 0305). The gift was taken out. Nothing holds a program to `lineClose`, as nothing did for `HCALL`.
- `MPR_INTERFACE_1` to `_3` and two records of `LsaQueryTrustedDomainInfo` were claimed, and no type of these headers' evidence has the name. The rows were taken out: level 0 alone, and class 6 alone, are declared.
- `clfsmgmtw32`'s two were drafted, and taken out on reading the lines. `QueryLogPolicy`'s page does not say that its size is in bytes. `InstallLogPolicy` is told a length inside the record, and nothing held that number to what is lent.
- `RasEntryDlgA` was lent a record whose first field is its own size, for a program to write. `TestARecordIsAsLongAsTheHostIsTold` refused it. The function's page says that the size must be the record's, and one row more says so.
- `WlanExtractPsdIEDataList` was taken out: its list's rows say where bytes are by their distance from the row, so a list read row by row loses them.
- **Eleven quotations were not their page's words.** I had written them from a neighbour's page or from memory. A script then looked for each quotation in the pages as they were read, and the eleven were written again. One of the pages, `RemoveIScsiPersistentTargetA`'s, says that its portal may be NULL, which the row had not said. The script is not kept; nothing in the check does this.

## Checks

Run by name, and passed: the evidences, what Windows is lent, the callbacks' sentences, the published counts, the hand modules and their prototypes (287 in 48 headers), clang on both triples (11,520 declarations), a handle's failure, a record's length, a kind's end, what a draft does not say; `cmd/check`'s two of comments and planted faults; `planted`, before the eleven were written again. `cmd/check` whole was not run.

## Left out, and why

| functions | why |
|---|---|
| `dhcpsapi`, about 99 | each address inside the answer is freed apart, and the generator frees the outer block alone; `DhcpGetSubnetDelayOffer`'s page contradicts itself |
| `hbaapi`, about 56 | the pages say nothing more |
| `shlwapi`, `ip2string`, about 50 | they answer an address in the program's own text |
| `wdsclientapi`, about 13 | a text that is good until a later call |
| `tapi`, the asynchronous ones, and `phoneSetButtonInfo` | they answer the number of a request, and the page does not say whether the memory is still read |
| `slpublic` 4, `sspi`, `userenv`'s lists, `ndfapi` | nobody says who frees, or only the first of a linked list would be read |
| `winfax.FaxSetLoggingCategoriesA` | a record that holds an address |
| `rpcdce`'s vectors | freed through a pointer to the pointer |
| 25 or so more | the page is gone (404) |

The pages that say it plainly are nearly read out; how nearly was not counted.

## Not built

- A kind that is a number for the generator, `HLINE`, `HPHONE` and `HCALL` first: `kind` rows for `tapi`'s functions, and the end of each kind.
- A word for an address inside the program's own text.
- A text lent until a later call of the host's.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | not measured, owed. 31 target files are 308 lines longer, and `ntddscsi.oro` is new |
| proofs | none: no program calls them |
| compiler, language | none |
| generator | none |
| declarations | functions drafted 8,028 → 8,134; sets 2,734 → 2,783; records 1,331 → 1,365; held to the 32-bit libraries' byte counts 7,872 → 7,977 |
| evidence | 229 rows, one file |
| programs, tests | none new |
| refusals | none changed |
| emitted text | not compared, owed to the check: no declaration that was there has changed |
| rule made less general | none |
| published counts | of the flat API, callable with the structs the target declares 5,607 → 5,609, 45.1%; with every struct 6,029 → 6,030, 48.4% → 48.5%; callable and it links 4,864 → 4,866, 39.1%. Pinned in `tooling_test.go` |
