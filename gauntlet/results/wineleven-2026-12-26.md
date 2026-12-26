# Win32's functions, the eleventh stage: a pointer whose direction the header does not say

2026-12-26, on `win-eleven`, after [winten](winten-2026-12-26.md). The drafted functions are 7,727, 47 more. Three programs of `examples/win` call what this group kept out.

## 1. What a direction is, and what it is not enough for

What a declaration says of a pointer is three things: a **direction**, who reads and who writes; an **extent**, how many bytes; a **lifetime**, until when. The directions are a lattice whose top is both, and both is the claim that is never false. So a direction alone could be taken as both, and nothing guessed. It would settle nothing: the extent and the lifetime are not in the header either, and a wrong one of them lets Windows write in a table the program believes unchanged.

This stage began with a rule that forgot the third, and it was wrong: §3.

## 2. The 712, sorted

Each was drafted under every assignment of a direction to its silent pointers, `_In_`, `_Out_` and `_Inout_`, by the generator itself.

| what would settle it | functions |
|---|---|
| no direction: something else keeps it out | **441** |
| drafts only where the pointer is filled, which is false of most by their names, `Set`, `Create`, `Free`: given, it holds an address | 81 |
| a person who has read its page | 190 |

Of the 441, the next reason: 170 a record that holds an address, 133 an address answered through a pointer, 42 a pointer to what the header does not say, 23 a union with no whole member or with an address, 12 a layout that differs between the two targets, 11 a function given, and others.

**What the task asked about by name**, over all 712:

- **SAL in a header the survey did not read**: none. Each name was looked for in every `.h` and `.idl` of the SDKs 10.0.26100.0 and 10.0.19041.0. Five are in another header too, and none of the five has an annotation there.
- **The SDK's documentation on this machine**: none. There are `dbghelp.chm` and `debugger.chm`, for no function of these.
- **A rule the evidence has already, or a word of the header**: one declaration. Comments say a direction for six, five of them COM; the sixth is `ScriptCPtoX`. `DHCP_CONST` is `const` in C++ and nothing in C, and says 28 functions of `dhcpsapi` read what they are given: 12 of them would draft only if it were filled, so none is declared by it.
- **`const` after a pointer's typedef is no evidence**: `LPLINECALLPARAMS const p` says the parameter is not changed, and nothing of what it points at.
- **The A form and the W form say the same nothing**, and a parameter's name, `lphCall`, `lpdwRings`, was not taken for evidence.

By header, the first are `tapi` 164, `rpcndr` 130, `winldap` 79, `dhcpsapi` 69, `winddi` 43, `uiautomationcoreapi` 25. 108 of `rpcndr`'s are kept out by a stub's message, which no program has. Ten members of each of the six groups of the 441, drawn by lot, were read with their prototypes, and the 81 by name: each is where it belongs.

After this stage 636 have that reason, and nine have a truer one.

## 3. The rule that was wrong, and what is built

TAPI's records say in their first field, `dwTotalSize`, how many bytes of memory they lie in, and [its page](https://learn.microsoft.com/en-us/windows/win32/tapi/variably-sized-data-structures) says that the application sets it and TAPI fills the rest. So the first rule was: a function given one, whose name has `Get`, fills it. It gave 42 functions.

**Nine of the 42 fill the record after they have answered.** The pages of `lineGetAgentCaps`, `lineGetAgentStatus`, `lineGetAgentInfo`, `lineGetAgentSessionInfo`, `lineGetAgentSessionList`, `lineGetAgentActivityList`, `lineGetAgentGroupList`, `lineGetGroupList` and `lineGetQueueInfo` say "Returns a request identifier if the asynchronous operation starts". The program's table would be another's by then. It was found by reading the return value on each page, after the tests had been written, and no test would have found it. The rule by the name is gone.

What stands:

- **`total F`**, a claim of a type: its first field F, four bytes, says how much memory it lies in. A function given one takes `p ∈ Array(0..255) inout`, `where len(p) >= 4` and the number its first four bytes say `<= len(p)`. Without the claim, `lineGetDevCapsA` would take a record of a fixed size and a `dwTotalSize` of any, and Windows would write past it.
- **A row for each function**, `sal P _Inout_`, whose evidence is its own page's "Returns zero if the request succeeds". 33 are declared so.
- **The nine are `left`**, with their reason, so that nobody adds them.
- **`acmStreamOpen` may not ask for `ACM_STREAMOPENF_ASYNC`**: a conversion would go on in memory given back.

**Fourteen more by a page each**: `lineTranslateAddressA`, `lineNegotiateAPIVersion`, `phoneNegotiateAPIVersion`, `lineGetNumRings`, `lineGetStatusMessages`, `phoneGetRing`, `phoneGetVolume`, `phoneGetGain`, `phoneGetHookSwitch`, `phoneGetLamp`, `ScriptCPtoX`, `MsiSummaryInfoSetPropertyA`, `GetIScsiVersionInformation`, `DhcpGetVersion`.

## 4. A fault found: a text read past its end

`lineAccept(hCall, lpsUserUserInfo ∈ String, dwSize)` was drafted, and `dwSize` was held by nothing: Windows reads so many bytes, whatever the zero says. **Fourteen functions let it**: `lineAccept`, `lineAnswer`, `lineDrop`, `lineSendUserUserInfo`, `phoneSetDisplay`, `tapiRequestMediaCall` and its A form, `SysAllocStringByteLen`, `CryptStringToBinaryA` and its form with NULL, `WinHttpAddRequestHeaders`, `GetStringScripts` and its form with NULL, `VerifyScripts`. No program of the tree calls them. Each takes a table now, whose length is the count or bounds it.

`TestATextsLengthIsNotSaidApart` finds them: a number right after a text, named as a length, that no condition holds. Ten are another thing's size, and are listed with what. Planted: two as they were. It reads a parameter's name, so a count called otherwise, or that does not come right after, is not found; the wider search by hand was read and had no more.

## 5. Three programs

| program | what it does | held to | what it needed |
|---|---|---|---|
| `dial.oro` | what is dialled to reach a country, and whose a number is | the telephone service's list in the registry, and its names in `tapisrv.dll` | `lineGetCountryA`, and `tapi.countries` over it |
| `voice.oro` | a recording in µ-law or A-law made into plain waves, and back | G.711, written in Go: each of the 256 bytes of each law, and 3 MB in two channels | `acmStreamPrepareHeader`, `acmStreamConvert`, `acmStreamUnprepareHeader`: `msacm.converted` |
| `entries.oro` | what a directory server says of whoever a filter finds, as LDIF | an LDAP server written in the test, on this machine | `ldap_search_sA`, `ldap_first_attributeA`, `ldap_next_attributeA`, `ldap_get_values_lenA`, `ber_free`, `ldap_set_option`: `winldap.entries` |

On both targets. None makes a window, changes the machine or asks for rights. Planted, and each seen: a rule read where another is; a list not asked for again with the room it needs; the sound copied out where the converted is; half of each value.

**What each new declaration's failure is**

- The 33 of TAPI and `lineTranslateAddressA`, the two `Negotiate` and the seven that answer numbers: `r`, a `LONG`, 0 good and below 0 the error. `LINEERR_STRUCTURETOOSMALL` where the room is less than the record's own fields; where it is more and not enough, 0, and `dwNeededSize` above `dwTotalSize`.
- `tapi.countries`: `(r, z)`, the same number, and z as it was given where r is not 0.
- `msacm.converted`: `(r, used, made)`, r an `MMRESULT`, 0 good, 7 where there is no memory; `made` empty where r is not 0.
- `winldap.entries`: `(r, z)`, r LDAP's error; what was found before it is told, and is in z. `version` and `referrals`: the error.
- `ScriptCPtoX`: an `HRESULT`. `MsiSummaryInfoSetPropertyA`, `GetIScsiVersionInformation`, `DhcpGetVersion`: 0, or an error of Windows'.

No declaration of this stage answers a handle, so none is an `Option`.

## 6. What failed first

- The rule of §3.
- Five private functions of `winldap` answered an address as a number, or took one, which is not what clang calls; and two records had names clang does not know. `TestWin32sDraftsAreClangs` and `TestAStructsLayoutIsTheCCompilers` found them.
- `voice` asked `ACMSTREAMHEADER`'s addresses as numbers first, and their set was not proven: they are `ptr`.
- `entries` had two loops not proven to end, and on windows32 a base 64 of a value of any length: a bound more than a message can hold, and 2^30.
- `dial`'s test held the names to the registry's own, and they are the resources of `tapisrv.dll`: `Virgin Islands, British` for `British Virgin Islands`, and a few more.
- A fourth program, over `ExtractFilesA`, was dropped: Microsoft's page for it was not found, so nobody read what its last argument is.
- A run of nine tests in one process was ended at 2 GB; each passes alone.

## 7. Walls and what was not done

- **No rule asks whether a function is done when it answers.** It was found here because the pages were read. A function whose SAL says `_Out_` and whose work is asynchronous would be drafted. How many are was not looked into, and it is worth a stage: overlapped files and sockets, requests of printers, sessions and WinHTTP.
- `winldap`'s modify and add, a list of records each with an address of a list: by hand, when a program wants them.
- `rpcndr` and `winddi`: nothing for a program to give.
- What is left of the 190 wants a page each; most of what is left of `tapi` wants an open line, and this machine has none.
- `tapiRequestMediaCallA`'s page is gone, 404. Its count is the table's own length now, which is never past it.

## Paid and bought

- **Paid, in lines**: 29 of the generator, none of the compiler or the language; 91 rows of `prose_eleven.tsv`; about 180 by hand in three headers; 231 of three programs; 537 of two test files, and 13 of two others.
- **Compile time**, the least of 4 on a shared machine, windows and windows32, ms: `dial` 2,398 and 2,495, `voice` 2,270 and 2,126, `entries` 2,954 and 2,754, with other sessions at work. Nothing else was timed.
- **Code size**, bytes: `dial` 17,920 and 19,968, `voice` 17,408 and 19,456, `entries` 22,016 and 22,528.
- **Proofs**: `dial` 378 integer operations and 29 loops, `voice` 310 and 33, `entries` 269 and 25: each operation bounded and each loop proven to end.
- **Test time**: the three of `cmd/build` 80 s; the new one of `gauntlet/stdlib` 1 s.
- **Less general**: the fourteen of §4 take a table; `SysAllocStringByteLen_null` makes an empty text only, where Windows can leave one unwritten; `acmStreamOpen` opens no stream that goes on by itself; a text that ends in a zero is given to `GetStringScripts`, `VerifyScripts` and `WinHttpAddRequestHeaders` with its length, and not -1.
- **Refusals changed**: none of a program in the tree.
- **The published counts**: 7,727 drafted, where `CLAUDE.md` says 7,680 once and `README.md` twice. `TestPublishedCountsAreTheCounts` passes, and does not read that number. The 131 by hand is as it was.
- **Bought**: three programs; 47 functions, and three folds over what was out; fourteen reads past a text ended, and a test that finds the next.
- **Owed**: `cmd/check`, where three programs join the pins; §7's first line. `TestATestBesideOthersSetsNothing` fails, and not by this: it names `TestATextsPartsAreGos` of `cmd/build/libtext_test.go`, which this did not touch.
