# A program has no addresses — 2026-12-01

Finding 213, found answering hamza's question about a message's `lParam`, and fixed ahead of the plan. hamza:
"go ahead. show me the options with examples in the research note". The note, on what a callback is lent, is
[callback-lent-research](../../docs/callback-lent-research.md); this is the hole closed first. Findings 214 and 215 were
found while building it.

## What was wrong

ADR 0084 item 3: no load or store without a view, there is no `unsafe`, and the only trusted code is a host
declaration. It was kept for buffers and handles. It was not kept for `ptr`, the LLVM layer's set of addresses, whose
operations any program could name. Each of these compiled, on both triples:

| program | what it did |
|---|---|
| `winnt.RtlZeroMemory(llvm.null(), 8)` | access violation |
| `llvm.store_zero(llvm.offset(llvm.null(), 1234567))` | access violation |
| `HeapFree` of one block twice | heap corruption, `0xc0000374` |
| `llvm/os.release` of an address that is no region | access violation |
| `str.at(1234567)` printed | access violation: an integer was a String |
| `SetFilePointerEx(h, 0, llvm.offset(llvm.null(), 1234567), 0)` | access violation |
| in a window procedure, `lstrcpynA(b, x.offset(x.null(), l + 16), 32)` | the notification's code on x86_64; on i686 the wrong field, silently; at a made-up integer 0, silently |

The domain of each is stated by no header and decided by nothing: which addresses are mapped, whose region each is in,
until when.

## The algebra

`ptr` is an abstract set. A client that has no operation answering a T and none taking a T is parametric in T
(Reynolds 1983): it has no T, whatever T is. So the rule is about signatures, and there is nothing to decide about a value:

- **A definition outside the target's own layers names no operation, declared or defined, with `ptr` among its
  parameters or in its result** (`core/address.go`). The target's own definitions, the allocator's and the maps', are
  the declarations' trust. A library's `provides` fragment is a program's text and is checked as one.
- **Its header has no `ptr`**, through a set of its own or a record's field either: an entry point's caller would give one.
- **An entry point's parameter with no set, or in `Any`, is not made one by its use**, directly or handed on.
- **`Option(ptr)` at a parameter is no address** (ADR 0084 item 9): its NULL is `'none`, and nothing gives a program a
  `'some`.

`inttoptr` was in the header of `str.at` as an integer, so it is two operations now: `llvm.pointer`, whose result is
an address, and `str.at`, whose parameter is one.

**A pointer Windows gives for the life of the process is a kind of its own**, as a handle is (item 13):
`GetCommandLineA` answers a `processenv.CommandLine`, which `lstrlenA` and `lstrcpynA` take; what `lstrcpynA` answers,
the address of the copy, is an `LPSTR`, which nothing takes.

## What changed

- `targets/win32`: eight parameters `ptr` → `Option(ptr)` (GetDateFormatA, GetTimeFormatA, CreateFileA, SetFilePointerEx, GetObjectA,
  CreateWindowExA, InvalidateRect, TrackPopupMenu: those the SDK lets be NULL), and the command line's kind. Every `x.null()` in a
  program, 99 sites in 48 files, is `'none`.
- The generator declares a pointer `Option(ptr)` where SAL says `_opt_` or `_Reserved_`, and the hand declarations are
  held to the same list: one that is bare where the SDK lets it be NULL, and is its declaration's one address, is refused.
- `TestAProgramHasNoAddresses`, `TestAFragmentHasNoAddresses`, `TestAnUnclaimedParameterIsNoAddress`: 13 programs on two
  triples, three headers, a fragment, two entry points, each refusal's reason read; and what stays, run on both.

## What failed first

- **Two host types of one host text are one type.** `CommandLine` was first `host "CHAR*"` as `LPSTR` is, and the copy's
  address passed as the command line: the test written for it compiled. It is `COMMANDLINE__*` now, as C's handles are
  distinguished.
- **`Option(ptr)` in a program's own header was refused**, its words read one by one. Read as a parameter's set now, and a
  definition taking one is in the test.
- **The handle test's witness of "a pointer is no option" was `x.null()`**, and a replacement by pattern made it vacuous:
  `'none` where an Option is wanted is right. It is a handle now. The same replacement made the book's example vacuous.
- **A map of strings on Windows did not compile**: the pass that writes a value's cell calls `str.at` by its name with the
  integer it had taken. W5 refused it in the pretest (*int … flows into llvm/str.at's argument 1, which is ptr*); the
  emission step has no such program, whose one map of strings is keyed by them and not valued.
- **Two acceptance programs passed an address**: `enum-param` a NULL handle where the prototype has `_In_ HANDLE`, which C
  does not allow either, and `wide-call` an ignored handle. Their witnesses are functions whose every pointer may be NULL, the
  expected answers a C program's on this machine (`HeapQueryInformation`: 122 and 87; `RmRegisterResources`, seven
  arguments: 6; `HttpQueryServiceConfiguration`, eight: 87).

## Found on the way

- **214. The Win32 generator declared every `HRESULT` a pointer**, and every enum whose name is capitals beginning with H: the rule
  for a handle the headers do not place was asked before whether the type is an integer. 2,452 of its 11,284 declarations.
  An integer is asked first now. No program here called one.
- **215. A quoted name could be the compiler's own.** `` `#null:windows/windef:HWND`() `` was a window that is none, and a parameter
  named `` `#k` `` took the binder a tuple is eliminated by (the program was refused saying that `#tk1` is not bound). Names with a `#` are kept
  from programs by that character, so the reader refuses it (`TestAQuotedNameHasNoHash`). No target, library or program
  used one.

## Not built

- **`Any` at a Windows entry point** is its use: `f(x ∈ Any) (String) { x }` takes a pointer and answers it as a String. Refusing it was built and
  removed: a parameter with no set is `any` in its header already, so the rule refused `print_str(s)` and 73 programs with it. What a
  program cannot get from it any more is an address.
- **The other direction.** `SendMessageA(h, 12, 0, 1234567)`, WM_SETTEXT at an integer, still compiles and still crashes: the
  four arguments are integers, and what they mean is the message's. It is in the research note, with the callback's, since
  they are one family.
- **An `&x` struct argument inside a target's own definition** is refused (`cell(S) is required here`), where a
  program's call takes it; found writing the note's prototypes, which use an `inout` cell there.
- **A callback's claim takes no `where`**, and **a host `ensure` names another module's operation only by its whole path**:
  both met by the prototypes.

## The faults

`PlantAddressesNamed`, `PlantAddressSetFree`, `PlantFragmentIsTarget`, `PlantAddressInferred`, `PlantHashQuotable`: each makes a refused program compile. In the tooling, a security attribute declared bare is caught.
The allocator's capacity law (`TestARegionIsAnsweredByItsCapacityClass`), whose program names the allocator's own terms,
runs under the first.

## Paid and bought

- **Bought**: the six crashing shapes, the heap's corruption and the silent wrong answer refused, by a rule on signatures.
- **Programs refused that compiled**: those that name an address. Here, the two acceptance programs and one test.
- **Emitted text**: one program of 719, `examples/map/words.oro` on windows: `inttoptr` then a `getelementptr` of 0, where it
  was `inttoptr`. Its machine code at -O2 is the same, 6,195 lines, comments and labels' names aside.
- **Run time, code size**: none (the same code). **Proofs**: 14,881 of 14,933 operations and 2,150 of 2,463 loops, unchanged.
- **Compile time**: one walk of each definition's names at load; not measured apart.
- **Compiler**: `core/address.go` 119 lines, `emit/address.go` 43, `ir/pipeline.go` +44. Language lines: none.
- **Less general**: a program that managed memory by hand, `HeapAlloc` and `HeapFree`, is no program of the language.
  Declared calls a program can make: `HeapAlloc`, `HeapFree`, `HeapSize`, `VirtualAlloc`, `VirtualFree` and `RtlZeroMemory` are the target's alone. The survey's "callable" figure for
  Win32 counts functions with a pointer a program passes as a value, and was not taken again: owed.
