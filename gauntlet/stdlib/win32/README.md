# What Win32's declarations are read off

`targets/win32` declares 5,840 functions of the Windows SDK's headers off this folder, beside the 131 declarations a person wrote (2026-12-24). This folder is the evidence, a row a name, and what a person says beside it. COM is set aside: no interface, no method.

| file | what it has |
|---|---|
| `HEADER.tsv` | a row a function (`fn`), a type it needs (`type`), a constant (`const`): its name, its facts, and for the first two its text as the header writes it, SAL and all, on one line |
| `headers.txt` | the headers read, in units, each a C file given to clang, with its defines and what is included before |
| `dlls.txt` | where several DLLs have a function, the one Microsoft's page names |
| `prose.tsv`, `prose_*.tsv` | what SAL does not say and a person read on the function's page: the name, what is said, of what, why |
| `unlinked.tsv` | what a header declares and no import library has |

A fact is `dll=kernel32`; `x86=8`, the bytes of its arguments by the 32-bit import library's `_F@8`, or `c` where the name says none; `x86=none`, that i686 has no such function, `ptr`, an integer of a pointer's width, `differs`, a type whose text is another there; `pack=8/1`, the packing on each triple; `no=…`, why no DLL is known.

## The mapping

A declaration is a function of its row, of the types' rows and of `prose.tsv`, and of nothing else (`gauntlet/stdlib/winhdr`).

| the header | here |
|---|---|
| a type's name, `DWORD`, `HANDLE` | a set of that name, once, in the module of the header that defines it: `minwindef.DWORD` |
| an enum | `-2^31..2^31-1`, and its members constants |
| a pointer to a struct nobody defines, a `void*` typedef named as a handle | a host set, a handle |
| `_In_` an integer, a handle | a parameter; `_In_opt_` a handle, `Option(HANDLE)` |
| `_In_z_`, `LPCSTR` | `String where nulfree(s)` |
| `_In_reads_(n) BYTE *p, DWORD n` | one table, `p ∈ Array(0..255)`, and `len(p)` where `n` stood, with `len(p) <= 2^32-1` |
| … whose count is `SIZE_T` | the table and the count, `where n <= len(p)`: `len` as a C integer has one width, and `SIZE_T` two |
| `_Out_writes_(n)`, `_Inout_updates_(n)` | the same, `inout` |
| `_Out_ T *r` | a result, `&r`, before the function's own; of a handle, `Option(HANDLE)`, NULL where the host wrote none |
| `_Inout_ T *x` | a cell, `x ∈ T inout` |
| `const T *x` with `_In_`, T a struct | a record, `&x` |
| `_In_opt_`, `_Inout_opt_` of a string or a record | two declarations: `F`, given it or its address, and `F_null` or `F_x`, for the other |
| an optional pointer that cannot be given | `Option(ptr)`, and `'none` is what a program has |
| `_Reserved_` | `NULL`, or an integer that is 0 |
| a struct | a record and its layout, `repr T c(…)`; its size is no label where a person says which field it is; a union is read as its member of the whole size, an integer first |
| a handle answered | `Option(HANDLE)`, `niche NULL`, but where a page says `INVALID_HANDLE_VALUE`, `niche -1` |
| `F` and `FA` and `FW` | `FA` (ADR 0091: a program's text is UTF-8) |
| a `#define` that is an integer constant, an enumerator | a constant, where a function of the header is drafted, and `winerror.h`'s; clang says which are and what each is, and one of two values on two triples is left out |

What SAL does not say is not guessed: the function is left out, in a comment line below its module, with why.

`prose.tsv` says: `sal P S`, SAL `S` of parameter `P`; `niche -1`; `notnull`, it always answers a handle; `back`, the texts and tables it is lent are the program's again when it answers; `counted P`, the text `P` is read by its count and needs no zero; `later P`, the host writes `P`'s memory after it has answered; `head`, a record is the first bytes of a longer one; `one P`, the byte given by `P` is one byte, and not bytes whose count SAL does not say; `ended P`, the host calls function `P` no more once it has answered; `ctx W P`, word `W` is what `P` is called with; `size F`, field `F` is the record's own size; `kept`, what is lent with it is the host's until later. A claim nothing asks for is refused.

## Writing

A person writes above the line `// ---- drafted off …` in `targets/win32/HEADER.oro`, and what is declared there is drafted no more; or adds a row to `prose.tsv`. Then

```
go run gauntlet/stdlib/wingen.go         # the declarations again, 1 s
go run gauntlet/stdlib/wingen.go -sdk    # the rows too, off the SDK, a minute or two
```

## Checked

In `gauntlet/stdlib/win32draft_test.go`, each refusing something planted first:
- `TestWin32sDraftsAreTheirEvidences`: the files are the draft, byte for byte; each function's row is declared or left out; no claim is idle.
- `TestWin32sEvidenceIsTheSDKs`: the rows of functions and types are what the headers say.
- `TestWin32sDraftsAreClangs`: on x86_64 and i686, clang gives each function the signature the loader reads in its declaration, each constant its value, each record its size, its alignment and its fields' offsets. clang reads the headers itself, and none of the generator's work.
- `TestWin32DeclarationsAreTheirPrototypes` (`win32hand_test.go`): what a person wrote.

## Not read

A header that is C++ alone, that needs a header the SDK has not, or that clang refuses in C: about sixty, among them `gdiplusflat.h` (622 functions), `jsrt9.h`, `chakrart.h`, `ole.h`, `WabUtil.h`, `wsman.h`, `AdsHlp.h`, `ddrawgdi.h`.
