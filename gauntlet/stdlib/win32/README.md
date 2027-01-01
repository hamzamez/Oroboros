# What Win32's declarations are read off

`targets/win32` declares 8,399 functions and methods of the Windows SDK's headers off this folder, beside the declarations a person wrote (2027-01-01). This folder is the evidence, a row a name, and what a person says beside it. Of COM's interfaces it declares those that `interfaces.txt` names, and no other.

| file | what it has |
|---|---|
| `HEADER.tsv` | a row a function (`fn`), a type it needs (`type`), a constant (`const`): its name, its facts, and for the first two its text as the header writes it, SAL and all, on one line |
| `headers.txt` | the headers read, in units, each a C file given to clang, with its defines and what is included before. `classes H` and `cplusplus H` are headers whose interfaces C++ alone has, in part or whole: their tables are written as C's first (`winhdr/classes.go`), and `TestAClassIsItsTable` asks clang of them in C++ |
| `dlls.txt` | where several DLLs have a function, the one Microsoft's page names |
| `prose.tsv`, `prose_*.tsv` | what SAL does not say and a person read on the function's page: the name, what is said, of what, why. The third stage's are `prose_more.tsv`, `prose_dirs.tsv` where the page alone says which way a pointer goes, `prose_four.tsv` the fourth's, `prose_five.tsv` the fifth's, `prose_six.tsv` the sixth's, `prose_seven.tsv` the seventh's, who frees what a function answers, and `prose_eight.tsv` the eighth's, `prose_nine.tsv` the ninth's, what a handle is where the call failed, `prose_ten.tsv` the tenth's, what four programs needed, and so on to `prose_sixteen.tsv`; `prose_dxgi.tsv` DXGI's and `prose_d2d.tsv` Direct2D's; `prose_twins.tsv` has the UTF-16 forms that say more than the other, and `prose_gdi.tsv` who makes, ends and is lent what is drawn with |
| `lends.tsv` | what a function keeps, once it has answered, of a table or a text it was given: a row a function, "What is lent" below |
| `unlinked.tsv` | what a header declares and no import library has |
| `exports.py` | asks this Windows' own DLLs, of 64 bits and of 32, for every name a declaration calls: an SDK's library may name a DLL that has not the function |

A fact is `dll=kernel32`; `x86=8`, the bytes of its arguments by the 32-bit import library's `_F@8`, or `c` where the name says none; `x86=none`, that i686 has no such function, `ptr`, an integer of a pointer's width, `differs`, a type whose text is another there; `pack=8/1`, the packing on each triple; `other=NAME`, a type it names that another unit of `headers.txt` defines otherwise under that name; `no=…`, why no DLL is known.

## The mapping

A declaration is a function of its row, of the types' rows and of `prose.tsv`, and of nothing else (`gauntlet/stdlib/winhdr`).

| the header | here |
|---|---|
| a type's name, `DWORD`, `HANDLE` | a set of that name, once, in the module of the header that defines it: `minwindef.DWORD` |
| an enum | `-2^31..2^31-1`, and its members constants |
| `double`, `float` | LLVM's two, `pub set DATE = llvm.double`: given, answered, left at an address and in a record; `num.of_double` reads one. A table of `float` is `Array(FLOAT)`, C's own four bytes an entry ([ADR 0323](../../../docs/decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md)) |
| a pointer to a struct nobody defines, a `void*` typedef named as a handle | a host set, a handle |
| a `HANDLE` that another function than `CloseHandle` ends | a host set of its own, by `prose_kinds.tsv` |
| `_In_` an integer, a handle | a parameter; `_In_opt_` a handle, `Option(HANDLE)` |
| `_In_z_`, `LPCSTR` | `String where nulfree(s)` |
| `LPCWSTR`, `LPCOLESTR`, a text in UTF-16 | its bytes, the lower of each unit first, `s ∈ Array(0..255)`, an even number of them, the last two 0. `stringapiset.wide(t)` is a program's text so, and the declaration's `where` follows from it |
| `_Out_writes_(n) LPWSTR`; an array of WCHAR in a record | its bytes, `2 * n <= len(p)`; `stringapiset.narrow(b, n)` is the text of `n` units, `units(b)` how many come before the zero |
| `_Inout_ LPSTR`, no size | left out, but where `within P` says that what the host writes fits |
| `_In_reads_(n) BYTE *p, DWORD n` | one table, `p ∈ Array(0..255)`, and `len(p)` where `n` stood, with `len(p) <= 2^32-1` |
| … whose count is `SIZE_T` | the table and the count, `where n <= len(p)`: `len` as a C integer has one width, and `SIZE_T` two |
| `const FLOAT x[4]`, an array by its length | a table, `4 <= len(x)` |
| `_Out_writes_(n)`, `_Inout_updates_(n)` | the same, `inout` |
| `_Out_ T *r` | a result, `&r`, before the function's own; of a handle, `Option(HANDLE)`, NULL where the host wrote none |
| `_COM_Outptr_opt_ I **p` of a method | a result too: a program that has no use for the object has it ended |
| `_Inout_ T *x` | a cell, `x ∈ T inout` |
| `const T *x` with `_In_`, T a struct | a record, `&x` |
| `_In_opt_`, `_Inout_opt_` of a string or a record | two declarations: `F`, given it or its address, and `F_null` or `F_x`, for the other |
| an optional table | two declarations: `F`, given it, and `F_null`, whose count is 0; with two that may be, `F_null_P` each and `F_null_tables`; with three, `F_null_P_Q` for each two as well |
| … of what no program can make a table of, which may be NULL | `Option(ptr)`, and its count a parameter that is 0 |
| an optional pointer that cannot be given | `Option(ptr)`, and `'none` is what a program has |
| `_Reserved_` | `NULL`, or an integer that is 0 |
| `_In_reads_(n)`, `_Out_writes_(n)`, `_Inout_updates_(n)` `T *p`, T a struct whose fields are all of one C type | a table of its records, `p ∈ Array(windef.POINT)`, and `len(p)` where `n` stood ([ADR 0323](../../../docs/decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md)): `Polygon(dc, corners)`. `_Out_writes_` and `_Inout_updates_` of one are the same table, lent `inout`: `LPtoDP(dc, corners)`. One counted in bytes stays bytes |
| `_In_reads_(n) T *p`, T an integer wider than a byte or another record of plain integers | its bytes, `p ∈ Array(0..255)`, `where k * n <= len(p)`, k its size: `GradientFill`'s corners are sixteen bytes each. A count of a signed type is `>= 0` too |
| `IN`, `OUT` alone, no SAL | a direction, and not that it is one: a person says `one P`, or it is left out |
| nothing at all | a person's row, `sal P S`, off the function's own page, which must say too that it is done when it answers: TAPI's `lineGetAgentCaps` fills its record later |
| fields of bits | the integer that holds them, `bits`, by Microsoft's packing; a comment above the record says whose bits are which |
| an array in a struct, of what is no byte | its bytes, `f[n]`, n bytes; of UTF-16, left out |
| a union with no member of the whole size, or with members of which none may be an address | its bytes, `u[n]`; where a member may be an address, a record given is left out |
| a struct | a record and its layout, `repr T c(…)`; its size is no label where a person says which field it is; a union is read as its member of the whole size, an integer first |
| a handle answered | `Option(HANDLE)`, `niche NULL`, but where a page says `INVALID_HANDLE_VALUE`, `niche -1` |
| `F` and `FA` and `FW` | `FA` (ADR 0091: a program's text is UTF-8); and `FW` too of gdi32's, whose `FA` reads the system's code page and not the program's, and where `prose_twins.tsv` says `apart` of it: `code page`, its page says that `FA`'s text is in the console's code page or a language's, and then `FA` is declared only over bytes, a `String` there being a false claim of é; or `less`, `FA` takes less |
| a `#define` that is an integer constant, an enumerator | a constant, where a function of the header is drafted, and `winerror.h`'s; clang says which are and what each is, and one of two values on two triples is left out |

What SAL does not say is not guessed: the function is left out, in a comment line below its module, with why.

`prose.tsv` says: `sal P S`, SAL `S` of parameter `P`; `niche -1`; `niche NULL`, a person read that it answers NULL where it fails; `notnull`, it always answers a handle; `back`, the texts and tables it is lent are the program's again when it answers; `counted P`, the text `P` is read by its count and needs no zero; `later P`, the host writes `P`'s memory after it has answered; `head`, a record is the first bytes of a longer one; `one P`, the byte given by `P` is one byte, and not bytes whose count SAL does not say; `ended P`, the host calls function `P` no more once it has answered; `ctx W P`, word `W` is what `P` is called with; `size F`, field `F` is the record's own size; `kept`, what is lent with it is the host's until later. A claim nothing asks for is refused.

And since the third stage: `is P S`, SAL `S` in place of what the header says of `P` (`#k` where it has no name); `one P`, also that `IN` or `OUT` is of one; `lent P`, the handle `P` is the program's again; `text P`, or `text` of the answer, a C string of the host's, `Option(winnt.HostText)`; `handle`, a type whose inside is the host's own;
`host P`, memory only the host can have made; `fixed`, a record that may be neither moved nor copied; `dll NAME`, the DLL its page names in place of the SDK's libraries'; `where E`, a domain its page states, one conjunct, in parentheses where it has an `||`; `first P`, the function keeps its name for what a program can call without table `P`, and is `F_P` with it; `left WHY`, a person read why it cannot be
declared. `host`, `fixed` and `left` leave a function out. `address F`, a record's integer field `F` holds an address, so the record does; `total F`, a record's first field `F` says how many bytes of memory the record lies in, so a function that fills one is given a table that is as long as it says; `number P`, an address the host asks a process about and checks itself, given as `basetsd.ULONG_PTR`;
`word`, a type the 32-bit header spells with a `#define`, of a pointer's width; `ordered`, a function's calls come one after another, and `ctx #k`, its context by its place.

And since the fourth: `within P`, a text the host writes over with no size said: a person read that what it writes is no longer than what it was given. `text` of a text in UTF-16 is `Option(winnt.HostWide)`, read by `stringapiset.read`.

And since the sixth: `zero F`, a record's field `F` says how many bytes follow the record, or where they lie, and none does, so the layout writes 0, or NULL where `F` is an address, and then the record holds none; and `where` of `F_p`, the form that is given record `p`, says it of a field of `p`.
And since the seventh, **a block Windows made, which a named function gives back** ([winseven](../../results/winseven-2026-12-26.md)). `freed by P G`: what `P` is answered, or `-` the function's own answer, is an address of a block that `G` frees; `G(2, @, n)` where it takes more than the address, `null` after it where the function is given NULL there and makes the block, and `also E`, that the page has it freed where `E` too.
`good E`, over `r`, that the call did what it was asked, where neither `_Success_` nor the answer's type says so (an HRESULT, an NTSTATUS and a BOOL do): what is there is read only then. `made P T [many N] [when Q V]`: there is a `T` there, or `N` of them, or bytes or a text, where the parameter `Q` is `V`; SAL often says it itself, `_When_(level == 1, …)`, and is read. Of a type: `list ROWS COUNT`, it begins with how many it holds;
and of a field that is an address, `text F` or `text F LEN`, a text to its zero or of `LEN` bytes, `bytes F N`, and `one F`, one record.

And of a method that makes an object over another, `keeps P` ([d2d](../../results/d2d-2027-01-01.md)): what it leaves is held with `P`, `q ↦ P`, and not with the object whose method it is. COM counts one object for another, and nobody counts an apartment: Direct2D's factory needs none, so a target drawn on a bitmap of WIC's could outlive the apartment that the bitmap is of, and `CoUninitialize` came before the target's last use.

And since the thirteenth, **a record that holds a table's address, given** ([winthirteen](../../results/winthirteen-2026-12-27.md)). `reads P`: the host reads the record at `P`, and what its addresses point at, in the call, writes none of it and keeps none of it. `P` is then a `T_given`, whose address is a table where SAL's `_Field_size_bytes_` or a row `bytes F N` ties it to a count, and the count is no field: the layout writes the table's length. A C string is a `String`, a record at an address is given in its turn, and `zero F` is NULL, of a callback too. `CertCompareCertificateName(1, record { pbData : a }, record { pbData : b })`. SAL's `_In_` alone does not say it: `WSARecvDisconnect` takes its record `_In_opt_` and writes the bytes it points at. Nor does its `_Out_` say that a record is an answer: `WSAConnect`'s `lpCalleeData` has to have an address and a length in it before the call, so it is given NULL.

| what is there | the declaration |
|---|---|
| a text, one record, a count of bytes | `Option(String)`, `Option(T)`, `Option(Array(0..255))` in the address's place |
| many records, many texts | a fold, `F(…, z, step)`, whose value is in the address's place, `step(acc, row)` for each |
| a record that holds addresses | `T_told`: each address the text, the bytes or the record that is there, `'none` where it is NULL; a comment above it names what is not told |
| by the level asked for | a function each, `NetUserEnum_1`, and `level` is no parameter |

The declaration that calls Windows is `F_made`, private; the block is copied and freed once by `targets/win32/held.oro`, which a person wrote; and **a program never holds the address**. Where a page does not say who frees, or on which heap, the function stays out.

**What a handle is where the call failed is said by a person, or the function is left out.** The header does not say it: NULL of most, -1 of some, and a handle to a program that was told the other. `niche NULL`, `niche -1`, `notnull`, or `number -` where what is answered is no handle at all (`FindExecutableA`'s 32 or less is an error), and it is a `basetsd.ULONG_PTR`.

**A record is as long as it is, and the host is told no more**: a field that is the record's own size is the layout's to write (`size`), and a number beside a record that says how long its memory is leaves the function out (`head`). `TestARecordIsAsLongAsTheHostIsTold` asks both of every declaration.

Four questions the header does not answer, each of which let the host read past what it was given until it was asked: is a record the first field of another in the SDK (`head`); does an integer hold an address (`address`); does another argument, a flag or a field, say that there is more (`where`, `size`); does a function write what its header says it reads (`is`: `FindMimeFromData` puts a zero over the last byte and takes it back, and a table that is a constant is in memory nobody may write).

## What is lent

A table or a text given to a function is taken to be kept by it, and never freed, unless its declaration says `P' ↦ _` ([ADR 0191](../../../docs/decisions/0191-what-a-call-is-lent-is-a-formula.md)). Nothing proves that sentence, and a false one frees memory Windows still reads, which is worse than a leak.
So each has a row in `lends.tsv`, a function, its parameters, a verdict, why, and the page read; or a `back` in `prose*.tsv`, which says it of every table and text of the function and was written before this file. The verdicts:

| | |
|---|---|
| `lends` | the call keeps nothing of it: the declaration says `P' ↦ _` |
| `keeps until G` | it is Windows' until `G` |
| `keeps` | it is Windows', or is no text at all, and the page says no end |
| `silent` | looked at, and not settled: what is missing is said |
| `before` | claimed by hand before this file, and not looked at again |

Why it lends is what the function's own page says, `page: …`, or one of seven rules. SAL says which way memory goes and not for how long, so it is no evidence; nor is a page that says nothing, alone.

- **A**, a text translated. A program gives `FA` a text, and Microsoft says that the ANSI function translates it to UTF-16 and goes on with that ([Working with Strings](https://learn.microsoft.com/en-us/windows/win32/learnwin32/working-with-strings)). What is kept, if anything is, is of the translation. It is taken of the DLLs the test lists, of a function whose `FW` exists, and of its texts alone, no bytes given beside them.
  Not of wininet, shlwapi, wldap32, dbghelp and tapi32, some of whose functions are not made so; and not of a parameter that may be something else than a text (`InsertMenuA`, `PlaySoundA`), nor of one the answer may point into (`CertStrToNameA`).
- **C**, computed or looked up. The call reads what it is given and answers a value, or writes it in the caller's memory, and changes nothing that a later call reads: there is nowhere to keep an address and nobody to read it. A function that answers an address that may be in what it was given is not one.
- **P**, in another place. What the call leaves behind is in the kernel, a file, a service or another machine, and an address of this process means nothing there ([Virtual Address Space](https://learn.microsoft.com/en-us/windows/win32/memory/virtual-address-space); [How RPC Works](https://learn.microsoft.com/en-us/windows/win32/rpc/how-rpc-works)). The row names the place and the page that says it is there. Not of a call that may be overlapped, which the kernel finishes later in this process's memory; nor of one that answers an object of a library inside the process, `OpenCluster`.
- **G**, drawn at once. GDI gathers only the calls that answer a Boolean ([GdiSetBatchLimit](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/nf-wingdi-gdisetbatchlimit)), so one that answers a count has drawn when it answers, and what it leaves is pixels.
- **T**, tested ([ADR 0327](../../../docs/decisions/0327-a-page-that-says-nothing-is-settled-by-the-default-and-a-test.md)). The page says nothing, and the default is that a function does not use what it was given once it has returned ([Ground rules](https://devblogs.microsoft.com/oldnewthing/20060320-13/?p=31853)). `keeps.c` asks it of the function on this Windows: its table is
  written over and made unreadable the moment the call answers, and what was drawn or made must not change. Not of a function `keeps.c` does not ask, nor of one whose page says the table is kept: the page is the authority.
- **NET**, the network management functions: what is sent is the caller's to allocate and to free ([Buffers](https://learn.microsoft.com/en-us/windows/win32/netmgmt/network-management-function-buffers)).
- **COM**, its libraries' functions, and each method of an interface: what goes in is allocated and freed by the caller ([Memory Management Rules](https://learn.microsoft.com/en-us/windows/win32/com/memory-management-rules)). A method has no row in `lends.tsv`, the generator saying it of every one. Where a method keeps an object it counts it, and nobody counts the apartment that object may be of: so `SetPrivateDataInterface` is `left` in each interface that has it, for what one has already is not said to rest on another from a call on.

A rule is a judgement of a person about a family, and weaker than a sentence about the function: a row says which it has.

## A handle of the kernel's

`CloseHandle` takes the handle it is given ([ADR 0306](../../../docs/decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)), so what gives one says so, `gives P` in `prose_handles.tsv`, and what is given one and keeps nothing of it says that, `lent P`. `gives` is of `-`, the function's own answer, of a parameter it is left in, or of a field, `P.f`; where it is left in one, the generator writes the condition the call succeeded under, `r != 0 ⇒`, from `_Success_`, the answer's type or a `good E`. Two rules beside the pages:

- **K**, resolved at the call. A handle is an index in the process's own table, and the kernel finds its object when it is called and keeps, if it keeps anything, a reference to the object ([Life Cycle of an Object](https://learn.microsoft.com/en-us/windows-hardware/drivers/kernel/life-cycle-of-an-object), [Object Interface](https://learn.microsoft.com/en-us/windows/win32/sysinfo/object-interface)). So a call that has answered keeps no handle: closing it ends the name, and what the kernel is doing goes on.
  Not of a library inside the process, which may keep the number and use it later: the thread pool (`SetThreadpoolWait`, the functions of its callbacks, `UnregisterWaitEx`), `SetStdHandle`, dbghelp's `Sym…`, `RegNotifyChangeKeyValue` and the like. Those say nothing, and a handle given to one cannot then be closed.
- **G**, one of the kinds [CloseHandle](https://learn.microsoft.com/en-us/windows/win32/api/handleapi/nf-handleapi-closehandle)'s page lists: an access token, a communications device, a console's input or screen buffer, an event, a file, a file mapping, an I/O completion port, a job, a mailslot, a memory resource notification, a mutex, a pipe, a process, a semaphore, a thread, a transaction, a waitable timer. What makes or opens one of them gives it.

Neither is said of a function that answers what is not the caller's (`GetStdHandle`, `GetCurrentProcess`), or answers it in some cases only: `CreateIoCompletionPort` answers the port it is given, and `DuplicateHandle`'s duplicate is the target process's. Each has a form by hand for the case that does, `CreateIoCompletionPort_null` and `DuplicateHandle_own`.
Not settled, and saying nothing: transaction and resource managers and enlistments, `MsiBeginTransaction`'s event, `GetNotifyEventHandle`, `FindExecutableImage` and its like, whose pages do not say.

## What another function ends

The header says `HANDLE` of an event log, a heap and a file alike, and `CloseHandle` ends the file alone. So what another function ends is a kind of its own, 124 of them in `prose_kinds.tsv`: `winbase.EVENTLOG` is what `OpenEventLogA` gives, what the functions of a log are lent, and what `CloseEventLog` takes. A program that gives it to `CloseHandle`, or to another kind's end, is refused by the kind; one that forgets the end is refused as a file left open is.

| a row | |
|---|---|
| `F kind P K` | `P`, or `-` the answer, or what `P` points at, is of the kind `K` of this module, or `mod.K` |
| `mod.K sub S` | `K` is one of `S`, a set several kinds are in: a function that takes any of them takes `S`, and each kind keeps its own end |
| `mod.T handle` | the header has a name for it, `typedef HANDLE HTHEME`: the name is the kind's |
| `F takes P` | `F` ends the one it is given, `where P ↦ _` |
| `F is P _Reserved_` | its page says that `P` is always NULL |

`gives`, `lent` and `good` are as above. Rule beside the pages:

- **E**, until its end. A page that names the function that ends a handle says how long the handle is good, until then. So a function its library has for such a handle is lent it for the call. The row names whose handle the function's page says it takes. It is a judgement, not a sentence of the page's: a library inside the process may keep what it is given, and the row is not written where its page says so.

**What can be waited for** is `winnt.WAITABLE`: a `HANDLE` is one, and so are a change notification, a socket's event and `BCryptRegisterConfigChangeNotify`'s, whose pages say that they are signalled. `WaitForSingleObject_any` and the `_any` forms of `waits.oro` take a `WAITABLE`, and `CloseHandle` still takes a `HANDLE`, which none of the three is. They are forms beside the plain ones for one reason: a `HANDLE` read out of a record Windows wrote, a process of `ShellExecuteExA`'s, is refused by the compiler where a set above `HANDLE` is asked (`kindHeld` in `ir/sorts.go`), and is taken where `HANDLE` is. The same way `winsock2.EVENT`, `http.HTTPQUEUE` and `cfapi.CFFILE` have a `HANDLE` in them, by an axiom a person wrote above the line, and `wdsclientapi.WDSHANDLE` is four kinds with one end.

A thing with no end of its own says nothing: `GetProcessHeap` answers a `HEAP` and gives none, so `HeapDestroy` of it is refused, which its page forbids; `GetWindowTheme` answers what `OpenThemeData` gave. `DeferWindowPos` takes one `HDWP` and gives another. 23 kinds have an end here and no maker, which is left out, most often since it is given a function that Windows keeps (`CreateTimerQueueTimer`, `RegisterWaitForSingleObject`, `TcRegisterClient`, the `…Subscribe…0` of fwpmu).

The header has a name of its own for three more, so no row makes a kind of them, and `prose_twelve.tsv` says who ends each: a pseudoconsole (`HPCON`, `ClosePseudoConsole`), and of `wincrypt` a store (`HCERTSTORE`, `CertCloseStore`), a certificate's context (`PCCERT_CONTEXT`, `CertFreeCertificateContext`) and a chain (`PCCERT_CHAIN_CONTEXT`, `CertFreeCertificateChain`). The last three are counted, and each function that answers one gives one count; a function whose page says that it frees the one before, `CertFindCertificateInStore`, takes it. A list of revoked certificates and a list of trusted ones (`PCCRL_CONTEXT`, `PCCTL_CONTEXT`) say nothing yet. By `prose_thirteen.tsv` a chain engine is ended by `CertFreeCertificateChainEngine` and a message (`HCRYPTMSG`) by `CryptMsgClose`; whether an engine keeps the stores it is made with no page says, so a store given to `CertCreateCertificateChainEngine` cannot be closed after, and `by_roots` makes one, uses it and ends it while the store is open.

Since the fourteenth stage ([winfourteen](../../results/winfourteen-2026-12-27.md)) a printer is a `winspool.PRINTER`, a watch over one a `PRINTERCHANGE`, which is a `WAITABLE`, and the file a job is spooled in a `SPOOLFILE`. The two last are written by hand, for each holds its printer, `ensure r ↦ hPrinter`, so that the printer is closed after them. A SID that `AllocateAndInitializeSid` makes is a `securitybaseapi.MADESID`, a `PSID` that `FreeSid` ends.

Since the fifteenth ([winfifteen](../../results/winfifteen-2026-12-27.md)) a BSTR is `bstr.Text`, by a line a person wrote above the line in `wtypes.oro`: what a function of `oleauto.h` leaves is read by `bstr.read` and the compiler writes its `SysFreeString` (ADR 0292). `gives P` of one has no condition: the compiler ends it on every path, so it is given on every path, `'none` where the call failed, for COM's rules have a call that fails leave NULL. `SysAddRefString` and `SysReleaseString` say nothing.

What a row cannot say:
- **A second count of one thing.** `AddRefActCtx` gives a right to one more `ReleaseActCtx` of the same handle, so it says nothing, and a context given to it cannot be given up.
- **An order between two kinds.** A list of the filtering platform's ends before its engine does, a stream of `peerdist` before its instance: `ensure k ↦ h` says so of what an answer holds, and under a condition, `(r == 0 ⇒ k ↦ h)`, it refused the right order too where it was tried. So neither is said, and the wrong order is accepted.
- **What a thread is left in.** `ActivateActCtx` puts a context on the thread's stack until `DeactivateActCtx`, which is told a number and not the context: a context released between the two is accepted.

`CommitSpoolData` is left out: it takes the spool file's handle and answers another, and its page does not say whose the first is where it fails. The texts and bytes given to `winspool`'s functions are not settled in `lends.tsv`, so they are taken to be kept.

Not settled, and still a `HANDLE` that says nothing, so a handle that is now of a kind cannot be given to it: `CancelTimerQueueTimer`, `HttpQueryRequestProperty`, `MprConfigServerRefresh`, `ReadUrlCacheEntryStreamEx`, `WdsCliGetImageType`, `WdsCliGetImageParameter`, `WdsTransportClientCancelSessionEx`, `FaxAbort`, `FaxInitializeEventQueue`, `FaxAccessCheck`, the functions of `winineti`, `winppi` and `winsplp`, `RouterLog…` (they have no page); `NPOpenEnum`, whose end is in two DLLs and not here; a fax port (`FaxOpenPort` has none); `DsBind…`, whose end takes the handle through a pointer and is not here; the routing table manager's (`rtmv2`), not read;
`SCardAccessStartedEvent`, whose end is told no handle; `PifMgr_CloseProperties`, which answers the handle where it fails; `DestroyPhysicalMonitor`, whose monitors come in a table; `CfDehydratePlaceholder`; the router's interfaces and transports, which nothing ends; `WSACancelAsyncRequest`; a remote machine's `HMACHINE` (`CM_Connect_MachineA`), 80 functions not read one by one, which Microsoft no longer supports.

## What is drawn with

A pen, a brush, a font, a bitmap, a palette and a region are made by a call and deleted by `DeleteObject`, a memory device context by `DeleteDC`, an icon by `DestroyIcon`, a metafile by its own two. `prose_gdi.tsv` says of each function which it does: it **makes** one and gives it, it **ends** one, or it **is lent** one for the call, by its page, by the table of makers and enders in [GDI Objects](https://learn.microsoft.com/en-us/windows/win32/sysinfo/gdi-objects), or by rule E above. A program that forgets one is refused, and so is one that deletes it twice or reads it after.

- **One `DeleteObject` for six kinds.** `HGDIOBJ` has the six in it, by axioms a person wrote in `windef.oro`, and what ends a set ends each kind in it, so `wingdi.DeleteObject` ends any. `windowsx` declares `DeletePen` and its five siblings as calls of it, of one kind each, so that what is said of a pen forgotten names `DeletePen` too.
- **Two kinds of context, each with its end**, both inside `HDC` and drawn on as any: one made is `wingdi.MADEDC`, which `DeleteDC` takes, and a window's is `winuser.WINDOWDC`, which `ReleaseDC` takes. Each end's page forbids it the other's, and the kind refuses it. `BeginPaint`'s is a plain `HDC`, which neither takes: `EndPaint` ends it, and that a program calls it is not asked.
- **What another owns gives nothing**: a stock object, `GetSysColorBrush`'s, what `SelectObject` answers, what `LoadIconA` and `LoadCursorA` share. What a call answers is the program's to end only where the declaration says that it gives it, whatever the call was given.
- **What the system takes over is taken**: a region given to `SetWindowRgn` or to `GetDCEx`, a cursor given to `SetSystemCursor`. A class's brush too, by `RegisterClassA_brush`, for one the program made; `RegisterClassA` is for one it did not. A call that said nothing would refuse the program: a handle given to one that may keep it cannot be ended after, and is still owed.
- **What is given in some cases only has a form that asks for them**: `PrintDlgA` with a context asked for and `PrintDlgA_null` with none, `LoadImageA_bitmap`, `_icon` and `_cursor` and `CreateIconFromResourceEx_own` of what is not shared, `GetThemeBitmap_own` of a copy, `SHGetStockIconInfo_icon`.

Not asked: that an object is out of every device context when it is deleted, which the pages forbid. And saying nothing: menus, which a window or another menu takes over while the program goes on changing them; image lists and accelerator tables; `wglMakeCurrent`'s context, `BeginBufferedPaint`'s target, `DrawDibBegin`'s and `ICDrawBegin`'s, which are kept until another call; what `SHCreateShellPalette` and `GetMetaFileA` answer, whose pages do not say.

## Writing

A person writes above the line `// ---- drafted off …` in `targets/win32/HEADER.oro`, and what is declared there is drafted no more; or adds a row to `prose_sixteen.tsv`. A module that is no header's, `view` (another process's memory, `winbase`'s mappings seen as a table) and `waits` (a wait for two to four handles) and `held` (what a target's own terms read at an address of a block Windows made), has a file of its own, which no header is asked about. Then

```
go run gauntlet/stdlib/wingen.go         # the declarations again, 1 s
go run gauntlet/stdlib/wingen.go -sdk    # the rows too, off the SDK, a minute or two
```

**A function that calls back once for each of many, and is done when it answers**, is a fold: the target's own `fn Enum…(f ∈ EACH_X, …)`, whose callback is `ordered`, and `pub fn xs(…, z, step)` that threads `step(acc, …)` through it with each text copied out (`wingdi.font_families`, `winnls.locales`, `imagehlp.modules`). A program never holds what Windows lent.

## Checked

In `gauntlet/stdlib/win32draft_test.go`, each refusing something planted first:
- `TestWin32sDraftsAreTheirEvidences`: the files are the draft, byte for byte; each function's row is declared or left out; no claim is idle.
- `TestWhatADraftDoesNotSay`: a rule that leaves a function out, or bounds it, by a function each; with its claim taken away, or its row changed, it does not.
- `TestWin32sEvidenceIsTheSDKs`: the rows of functions and types are what the headers say.
- `TestWin32sDraftsAreClangs`: on x86_64 and i686, clang gives each function the signature the loader reads in its declaration, each constant its value, each record its size, its alignment and its fields' offsets, each length a block is walked by and each place in it a number. clang reads the headers itself, and none of the generator's work.
- `TestAClassIsItsTable` (`win32classes_test.go`): the same of the interfaces that C++ alone has, asked in C++ of the header itself: each method's place in its class's table, and its type.
- `TestWin32DeclarationsAreTheirPrototypes` (`win32hand_test.go`): what a person wrote.
- `TestWhatWin32IsLentHasItsEvidence` (`win32lends_test.go`): each `P' ↦ _` has its row or its `back`, each row its declaration, and each rule the premises the headers can show. That a function keeps nothing, no test shows.
- `TestWhatIsLentMayBeTakenAway` (`win32lends_windows_test.go`): twelve functions, the page they were given made inaccessible once they answer, and what they left used. It refutes, and proves nothing.
- `TestWhatFreesTakesNoTable` (`win32five_test.go`): a function whose name says it frees takes no text or table of the program's, which was made on another heap or on none.
- `TestADraftTakesNoPrivateSet`: a record written by hand for its addresses is given to no drafted function.
- `TestEveryKindGivenHasItsEnd` (`win32kinds_test.go`): what is given of a kind of `prose_kinds.tsv`'s or `prose_gdi.tsv`'s another declaration takes, and none of these kinds is a `HANDLE`. `TestEachHandleHasItsOwnEnd` (`cmd/gen/kindsended_test.go`): programs that end one, forget it, and give it to the wrong end. `TestWhatIsDrawnWithIsDeleted` (`cmd/gen/drawdelete_test.go`) asks the same of what is drawn with, and `TestAPenIsDrawnWithAndDeleted` (`cmd/build`) builds and runs it.
- `TestAHandlesFailureIsReadByAPerson` (`win32nine_test.go`): each drafted function that answers a handle has a row that says what it answers where it fails, and says that; the nine that said NULL for -1 are planted, and without its row each is no declaration.
- `TestAHandDeclarationSaysWhatNoHandleIs` (`win32ten_test.go`): each hand declaration that answers a handle says what it answers where it fails, or is one of the seven listed there that do not, each with its reason; one more fails, and one mended and still listed.
- `TestATextsLengthIsNotSaidApart` (`win32eleven_test.go`): a number right after a text is that text's own length, or a condition holds it, or it is listed there with what it is; two that were neither are planted.
- `TestABlockIsGivenBackOnce` (`cmd/build/win32seven_test.go`): a million calls hold no more memory than one; a block not given back, given back twice, and a count read wrongly are each planted and seen. `TestEveryBlockIsDeclaredSoItCompiles`: each declaration of a block is called by a program that compiles.
- `cmd/build/win32programs_test.go`, and `win32four_test.go` to `win32ten_test.go`: programs of `examples/win`, their answers against Go's or a count by hand, on both targets.

## Not read

A header that is C++ alone, that needs a header the SDK has not, or that clang refuses in C: about sixty, among them `gdiplusflat.h` (622 functions), `jsrt9.h`, `chakrart.h`, `ole.h`, `WabUtil.h`, `wsman.h`, `AdsHlp.h`, `ddrawgdi.h`.
