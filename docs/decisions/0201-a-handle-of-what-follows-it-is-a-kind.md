# 0201 — A handle is of the kind of what follows it

Date: 2026-12-01
Status: Accepted (hamza, 2026-12-01: "agree to the recommendations", on [callback-lent-research](../callback-lent-research.md) §12's
first question, the kinds of a window's class). Extends [0146](0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md), and
[0141](0141-a-family-member-is-its-c-function-at-a-constant.md) to a member indexed by a name. **Built**:
[winclass](../../gauntlet/results/winclass-2026-12-01.md).

## Context

A message's number from WM_USER to 0x7FFF is its window class's. 1078 asks a rich edit control which line a character is on; to a tooltip it gives an address to read.
A member `w ∈ HWND` is sound only for the windows of its class, and `richedit.ExLineFromChar(w, 1234567)`, w a tooltip, crashed (the book's finding 216). The same shape is
in the handles: `HANDLE` is the kernel's number, which any call may be given, but a search's and a block of memory's are addresses in
this process that their functions follow, and `FindNextFileA` of a standard handle crashed (219).

## Decision

1. **A window's class is a kind.** `set RICHEDIT = host "RICHEDIT__*"`, the members of the class take it, its `Create` alone makes one, and `window` is
   its HWND. There is no way back.
2. **A C call's argument may be a C string constant**, `call CreateWindowExA(xs, "RICHEDIT50W", t, …)`: the member a C function indexes by a name, with no NUL
   in it, where the prototype has a C string.
3. **A handle that is followed in this process is a kind of its own**: `fileapi.FIND`, `minwindef.HGLOBAL`. A HANDLE is the kernel's number.
4. **A struct that is followed has a symbol only its maker gives** (ADR 0200): an INIT_ONCE's field is in `block`, which InitOnceInitialize and InitOnceExecuteOnce give.
5. **Every kind has an Option**, NULL its `'none`, whether or not a struct declares one.

## Why not

- **A claim on the class's name**, `where c == "RICHEDIT50W"`: outside the decided fragment, the same literal twice included (run); and the window keeps no name.
- **A `spec` of the class, in the window's set**: a record's field cannot carry a separation (refused today), and TinyRetroPad's window is in a record.
- **The kinds a chain of subsets**, a RICHEDIT an HWND wherever one is wanted: J's host types have no order, and `richedit.window(e)` says it where it is.
- **A kind for every class**: only where a number is the class's own. A list view's and a header's ranges are theirs alone, so their members take an HWND.

## Consequences

- A function that needs only a window takes an HWND (TinyRetroPad's `load_file`), and one that sends the control's messages its kind.
- **How long a handle lives is not said**: FindNextFileA after FindClose, and GlobalFree twice, compile and crash. That is ownership, ADR 0191's `h ↦ _` given and taken, and no
  kind states it ([win32-audit](../win32-audit-2026-12-01.md), set aside for hamza).
