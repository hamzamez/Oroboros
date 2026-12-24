# Win32's devices, databases, languages and media, 2026-12-24

The second round on the drafts of `targets/win32`, by programs first, for the headers that are neither the system's, the windows' nor the network's: winnls, compressapi, imagehlp, msi, msiquery, esent, sql, setupapi, cfgmgr32, mmeapi, rpcdce, winscard and what is near them.

## Programs

Each is in `examples/win`, has a test `cmd/build/win_NAME_test.go`, and is built and run for `windows` and `windows32`. All their integer operations are proven, 718 of 718, and 165 of 167 loops to end; the two left are catalog's, one of them the fold over a directory.

| program | what it does | compared with |
|---|---|---|
| `sums` | an executable's checksum (imagehlp) | the checksum computed in Go |
| `squeeze` | a file compressed and restored by four algorithms (compressapi) | cabinet.dll called by Go, both ways |
| `money` | an amount as seven countries write it (winnls) | the UTF-16 functions called by Go |
| `catalog` | a directory's files kept in an installer's database and asked back in SQL (msi, msiquery) | the files |
| `words` | a text's words counted in a database, closed, opened again and read in its keys' order (esent) | a Go map |
| `devices` | the devices present, by class (setupapi, cfgmgr32) | cfgmgr32's own list, by Go |
| `uuid` | UUIDs made and read (rpcdce, guiddef) | RFC 9562's example and arithmetic over 40 drawn |
| `sound` | the sound devices by name, none opened (mmeapi) | the UTF-16 functions called by Go |
| `drivers` | the ODBC drivers installed (sql, sqlucode) | the UTF-16 function called by Go; the 32-bit list by its count alone |

None changes anything outside the test's folder, opens a device or goes to a network.

## Said

- `prose_dev.tsv`, 45 claims, each by its page: 26 of a parameter's SAL (msiquery 14, winscard 6, sql and sqlucode 5, clusapi 1), 12 `back` (esent 10, compressapi 2), 5 `size` (winnls 2, imagehlp, consoleapi, rpcdce), 2 `kept` (WAVEHDR, MIDIHDR).
- No page of a `back` says in words that a buffer is let go. Each says what is answered of work that is done, and says nothing of keeping. That is what the claim rests on.
- By hand: winnls, `GetStringTypeA`, `LCMapStringA`, and a calendar's text and its number apart; mmeapi, six devices' records and the functions that fill them; msiquery, `OpenDatabase`; esent, `JetUpdate_null` and `JetMove`'s first row, a number the header has above the type that takes it; sql, an environment allocated in nothing, an attribute that is an integer, and `SQLGetInfo`, whose table is of eight bytes or more; msi, a file's hash; winscard, the readers and their groups; joystickapi, `joyGetPosEx`, which is asked with its flags.
- What each header is, above its drafts: winnls, compressapi, msi, msiquery, esent, sql, sqlucode, setupapi, cfgmgr32, imagehlp, lzexpand, mmeapi, mmiscapi, rpcdce, timeapi, avrt, winscard, joystickapi.

## The draft let the host write past what it is given

A `T *` with a direction and no count was drafted as a cell of one. Where the host takes it for a table it reads or writes past the cell, and nothing refuses the program. Found by asking each cell of one byte or word beside a free count.

- `GetStringTypeA` writes a word for each character of the text.
- `SCardIntroduceCardTypeA`, `FaxSetRoutingInfoA`, and, in others' headers, `CryptSetKeyParam` and its kind, read bytes counted by another argument.
- `MrmFreeMemory`, `EapHostPeerFreeRuntimeMemory` and `FreeEncryptedFileMetadata` free an address the host made; the cell was a program's.
- `CreateClusterNotifyPortV2` reads as many filters as it is told, of one.
- `waveOutWrite`, `waveInAddBuffer` and MIDI's three keep the header they are given after they answer.
- `SCardListReadersA` reads its groups to a second zero, which a String has not.
- `SQLGetInfo` writes an integer whole, whatever length it is told.

The generator now leaves out the bytes with no count, the records kept, and the lists of strings; the rest are by a row or by hand. A cell of one record beside a count, as `CreateClusterNotifyPortV2`'s was, is not looked for by the generator.

## Walls

- **`zero(T)` of a record with bytes in it**, `zero(guiddef.GUID)`: "its component guidCustomVersion … has no zero (data.md §4.6, X11): only an integer set holding 0, an Option and a record have one". How many bytes there are is the `repr`'s and not the set's. A program writes the record out. It meets every cell that holds a GUID or a name.
- **A constant beside a NULL**, `host expr call JetUpdate(s, t, NULL, 0, NULL)`: "a constant among JetUpdate's arguments makes it a member of JetUpdate's family (ADR 0141), typed by JetUpdate's own declaration, its parameters in order, and none is in scope". Neither `0` nor `size(r)` can be written where the function has no whole declaration. A private function takes the constant with `where cb == 0` in its place.
- The ones known: a table of words, of GUIDs or of records; an address answered, `UuidToStringA`'s; `SQLLEN`, which differs between the two machines, so no value is read from a row of ODBC; an enumeration by a function with no context word.

## A bug, not mended

The bound of a cell is not proven where an `Option(ptr)` stands before it and is `'none`. This is refused, and is true:

```oro
use windows/winscard
use windows/winsmcrd
use win/print
export fn main() {
    var u := array { 0 : k ∈ 0..15 }
    var room := 8
    x = winscard.SCardTransmit(0, record { dwProtocol : 0, cbPciLength : 8 }, array { 1, 2 }, 'none, u, room)
    ignore(print.print_int(x))
}
```

"requires len(pbSendBuffer) <= 4294967295 && pcbRecvLength <= len(pbRecvBuffer), which does not follow here". `SCardGetAttrib(0, 0, u, room)`, the same bound with no `Option`, is accepted. A guard `room <= len(u)` before the call does not help. With `room := 50` it is refused too, so no program seen is wrongly accepted.

## Paid and bought

- Nine programs, 442 lines, and nine tests, 93 s together on a machine in use. No compiler or language line; no refusal of the language changed.
- Compile time of a program and the time of the checks before and after: not measured.
- One commit, `0e324ad3`, was made with `TestWin32DeclarationsAreTheirPrototypes` failing: it was in one command with the test, which was not read first. The next commit mends it.

## Not done

- msdelta, patchapi, tapi, clusapi, resapi, bluetoothapis, winusb, cfapi, webservices, mfapi, oleauto and combaseapi have no program, and but for the claims above only their drafts. msdelta's pages, `PlaySoundA`'s, `mciSendStringA`'s and `waveOutGetErrorTextA`'s own were not found.
- winusb's pages say nothing of how long a buffer given with an OVERLAPPED is the host's. No claim is made, and a program can give none.
- ODBC's rows, a connection, and a smart card's words are declared from their pages and not run.
