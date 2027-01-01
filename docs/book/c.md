# 27. Calling C

[Chapter 24](targets.md) declared a host's function by writing the host's own text: `host expr "strings.Index(${s},
${t})"`, Go source with holes. That works for Go, JavaScript and Java, which have source to write.
Windows has none. Its operating system is a few thousand functions in DLLs, each described by a
C prototype in a header file:

```c
BOOL WriteFile(HANDLE hFile, LPCVOID lpBuffer, DWORD nNumberOfBytesToWrite,
               LPDWORD lpNumberOfBytesWritten, LPOVERLAPPED lpOverlapped);
```

So the question of this chapter is: **how does a program call a function that exists only as a C
prototype, and keep every promise this book has made: no unchecked index, no string that is not
text, no memory written behind its back?**

The answer is three sentences.

> **A C function is declared by its prototype**, and the call is written as C writes it:
> `call WriteFile(h, s, len(s), &put, NULL)`. How the arguments travel is derived from the
> processor's calling convention, not written.
>
> **Every pointer C passes is one of a few shapes**, and each is something this book already has:
> a table and its length, a string, a record, a cell for an answer, nothing.
>
> **A C struct is a record**, laid out as the C compiler lays it out, and checked against it.

The examples run on Windows, and need the Windows target ([chapter 24](targets.md)). They are in
[code/c/](code/c/). `go run docs/book/check.go docs/book/c.md` re-runs every block. Checked 2026-12-27.

---

## 27.1 Writing to the console, the way C does

<!-- file docs/book/code/c/write.oro -->
```oro
use win/print
use windows/processenv
use windows/fileapi

export fn main() {
    expect 'some(out) = processenv.GetStdHandle(4294967285) else "no output"
    hello = array { 104, 101, 108, 108, 111, 10 }
    (put, ok) = fileapi.WriteFile(out, hello)
    print.print_int(put)
    (put2, ok2) = fileapi.WriteFile(out, hello[4:6])
    print.print_int(put2)
}
```

<!-- run windows docs/book/code/c/write.oro -->
```
hello
6
o
2
```

`GetStdHandle(4294967285)` asks Windows for the console's output. (The number is C's
`STD_OUTPUT_HANDLE`, which is `(DWORD)-11`: −11 read as a 32-bit unsigned integer, 2³² − 11.) A
program may have no output at all, a window's program for one, so the answer is an `Option`: `'some`
of the handle, or `'none`. This program can do nothing without one, and `expect` (section 17.6) ends
it with its reason. Then `WriteFile` writes the six bytes of `hello`, the letters and a line break,
and answers how many it wrote, 6. The second call writes `hello[4:6]`, [chapter 14](tables.md)'s part of a table, positions 4 and 5:
`o` and a line break, 2 bytes.

Look at what the program did *not* pass. C's `WriteFile` takes five arguments: the handle, a
pointer to the bytes, how many bytes, a pointer to where it should store the count it wrote, and a
pointer that is usually `NULL`. The program passed two, a handle and a table, and got two answers
back, the count and whether it succeeded. Where did the rest go? Into the declaration.

---

## 27.2 The declaration

<!-- part targets/win32/fileapi.oro -->
```oro
    pub fn WriteFile(h ∈ winnt.HANDLE, s ∈ Array(0..255)) (put ∈ minwindef.DWORD, r ∈ minwindef.BOOL) where len(s) <= 2^32-1 ensure s' == s && s' ↦ _ && h' ↦ _ {
        host expr call WriteFile(h, s, len(s), &put, NULL) stdcall lib "kernel32"
    }
```

**`call WriteFile(h, s, len(s), &put, NULL)` is the C call, written as C writes it.** Each argument
is one of a few shapes:

| written | is | C sees |
|---|---|---|
| `h` | a parameter | its value |
| `s` | a table of bytes | a pointer to its first byte |
| `len(s)` | the table's length | a number |
| `&put` | a result of the declaration | the address of a cell, which the callee fills |
| `NULL` | nothing | the null pointer |

Read the header with that table. `s` and `len(s)` are one table: C's habit of passing a pointer and
a count separately, which is how a C function reads past an array's end when the two disagree, is
here one value whose length cannot be wrong. `&put` is C's *out-parameter*, the callee writing its
answer through a pointer, and here it is simply a result: `(put, ok) = WriteFile(…)`. And the
`where` bounds the length by the 32 bits C's `DWORD` holds. `ensure s' == s` says the bytes are the same
after the call, which is C's `const` in the prototype ([§24.5](targets.md#a-declaration-is-believed)), and `s' ↦ _` says the memory is given back:
`WriteFile` keeps no pointer into it, nor the handle, `h' ↦ _`, which matters when the handle is to be closed
([§27.9](#text-from-windows)). Together they make the call a *read* of `s`, so a buffer can be written
to the console, changed, and written again:

<!-- file docs/book/code/c/twice.oro -->
```oro
use win/print
use windows/processenv
use windows/fileapi

export fn main() {
    expect 'some(out) = processenv.GetStdHandle(4294967285) else "no output"
    var b := array { 104, 105, 10 }
    ignore(fileapi.WriteFile(out, b))
    b[1] := 111
    ignore(fileapi.WriteFile(out, b))
    print.print_int(b[1])
}
```

<!-- run windows docs/book/code/c/twice.oro -->
```
hi
ho
111
```

A declaration that said only the first might be a function that keeps the pointer and reads it later. The
buffer given to it would be *its* from then on, and the store into `b[1]` would be refused.

**`stdcall lib "kernel32"`** says the function is in `kernel32.dll`, using Windows' standard calling
convention. *How* five arguments reach `WriteFile` (which go in which registers, which on the stack,
how a struct is copied) is the processor's rule, and the compiler derives it. Nobody wrote it here,
and nobody can write it wrong.

**The declaration is read against Microsoft's own.** The target file is grouped by C header, as
the Windows documentation is: `WriteFile` is in `fileapi.oro` because it is in `fileapi.h`. And a
test reads every declaration against the prototype in the Windows SDK, position by position, so a
`DWORD` declared where the SDK has a pointer fails before any program meets it. [Chapter 24](targets.md) said a
declaration is believed. Here it is believed *and* checked, because the SDK states the types in
a form a program can read.

A part can be passed where a table is, as `hello[4:6]` was, and its bounds are an obligation like
any index:

<!-- file docs/book/code/c/no-past.oro -->
```oro
use win/print
use windows/processenv
use windows/fileapi

export fn main() {
    expect 'some(out) = processenv.GetStdHandle(4294967285) else "no output"
    hello = array { 104, 105, 10 }
    (put, ok) = fileapi.WriteFile(out, hello[1:5])
    print.print_int(put)
}
```

<!-- build windows docs/book/code/c/no-past.oro -->
```
oro: main, line 8: array { 104, 105, 10 }[1:5] is a segment, a part of its table, and its ends are outside it
```

`hello` has three bytes and the part asks for positions 1 to 4. In C, `WriteFile(h, hello + 1, 4,
…)` compiles and writes one byte nobody owns.

### Two parts of one buffer

C's `memmove(b, b + 2, 4)` takes two parts of one array, and Windows has it as `RtlMoveMemory`. Its
declaration returns nothing, which a header writes `()`, and it lends its first table, since it writes it:

<!-- part targets/win32/winnt.oro -->
```oro
    pub fn RtlMoveMemory(d ∈ Array(0..255) inout, s ∈ Array(0..255)) ()
            where len(d) <= sup(basetsd.SIZE_T) && len(s) == len(d) ensure s' == s && s' ↦ _ {
        host stmt call RtlMoveMemory(d, s, len(d)) stdcall lib "kernel32"
    }
```

(`basetsd.SIZE_T` is C's type for a size, 64 bits on one kind of Windows and 32 on the other, and
`sup` of a set is its greatest element: the length must be one the C type can hold.)

Can a call be given two parts of one buffer, one to write and one to read? Try it:

<!-- file docs/book/code/c/no-two-parts.oro -->
```oro
use win/print
use windows/winnt

export fn main() {
    var b := array { k : k ∈ 0..9 }
    winnt.RtlMoveMemory(b[0:4], b[2:6])
    print.print_int(b[0])
}
```

<!-- build windows docs/book/code/c/no-two-parts.oro -->
```
oro: main, line 6: `windows/winnt`.RtlMoveMemory is lent two parts of one buffer, b[0:4] and b[2:6], and a call owns what it is lent separately, so they must be apart: 4 <= 2 or 6 <= 0, which is false
```

Positions 2 and 3 are in both parts.
What a call is lent it owns, and it owns each thing *separately*: while it runs, the memory it writes is
nobody else's, not even its own other argument's. But a buffer can be split. Memory 0 to 3 and memory 4 to 9
are two pieces, and owning both is the same as owning the whole:

> b owned  =  b[0:m] owned, and separately b[m:n] owned.

So two parts may be lent to one call exactly where one ends before the other begins, and the compiler
proves it, from the numbers or from a test in the program:

<!-- file docs/book/code/c/two-parts.oro -->
```oro
use win/print
use windows/winnt

fn forward(b ∈ Array(0..255) inout, k ∈ 0..1000) where k <= len(b) {
    n = len(b)
    if n - k <= k { winnt.RtlMoveMemory(b[0:n - k], b[k:n]) }
}

export fn main() {
    var b := array { k : k ∈ 0..9 }
    forward(b, 7)
    print.print_int(b[0] * 100 + b[2] * 10 + b[3])
}
```

<!-- run windows docs/book/code/c/two-parts.oro -->
```
793
```

`forward` moves everything from position k to the front. The part it reads is `b[k:n]` and the part it
writes is `b[0:n - k]`, and they are apart where the second ends before the first begins, `n - k <= k`:
the test says it, and inside the `if` the call is proven. Positions 7, 8 and 9 became 0, 1 and 2, and
position 3 is still 3. Where the parts do overlap, move the elements one by one, in the order that reads
each before it is overwritten; [examples/native/tail-win.oro](../../examples/native/tail-win.oro) does both,
carrying the unfinished line of a file to the front of its buffer before the next read.

---

## 27.3 A string for C

C has no strings. It has a pointer to bytes, and the string ends at the first byte that is 0. So a
string with a 0 inside, U+0000, is cut short by every C function that reads it, and a file name
`"notes\0.exe"` opens `notes`. [Chapter 10](text.md) called a string with no U+0000 in it `nulfree`, and a C
string parameter says so:

<!-- part targets/win32/libloaderapi.oro -->
```oro
    pub fn GetModuleHandleA(p ∈ String) (r ∈ Option(minwindef.HMODULE)) where nulfree(p) ensure p' ↦ _ { host expr call GetModuleHandleA stdcall lib "kernel32" niche NULL }
```

Its answer, `Option(minwindef.HMODULE)` and `niche NULL`, is [§27.4](#a-handle-is-a-type-of-its-own)'s, and `ensure p' ↦ _` is [chapter 26](memory.md)'s:
the call keeps no part of the text it was given. A literal is decided at once:

<!-- file docs/book/code/c/no-nul.oro -->
```oro
use win/print
use windows/libloaderapi

export fn main() {
    m = libloaderapi.GetModuleHandleA("kernel32\u{0}.dll")
    print.print_str("loaded")
}
```

<!-- build windows docs/book/code/c/no-nul.oro -->
```
oro: main, line 5: `windows/libloaderapi`.GetModuleHandleA's `where` is false at a call: `windows/libloaderapi`.GetModuleHandleA requires nulfree("kernel32\u{0}.dll"), which does not hold
```

And a string from anywhere else passes through a test, which is the proof:

<!-- file docs/book/code/c/cstring.oro -->
```oro
use win/print
use windows/libloaderapi

fn loaded(name ∈ String) (String) {
    if nulfree(name) {
        case libloaderapi.GetModuleHandleA(name) {
            'some(m) -> "yes"
            'none -> "no"
        }
    } else {
        "a NUL in the name"
    }
}

export fn main() {
    print.print_str(loaded("kernel32.dll"))
    print.print_str(loaded("nosuch.dll"))
    print.print_str(loaded("kernel32" ++ string_of(0) ++ ".dll"))
}
```

<!-- run windows docs/book/code/c/cstring.oro -->
```
yes
no
a NUL in the name
```

`GetModuleHandleA` answers whether a library is loaded: `kernel32.dll` always is, `nosuch.dll`
never, and the third name never reaches Windows. Inside `if nulfree(name)` the call is proven, by
[chapter 18](claims.md)'s rule: a condition is a fact in its branch. The string itself is passed as it is, with
no copy: this language's strings are UTF-8 bytes, and a string with no 0 in it already *is* a C
string.

The test is needed for a string that comes from outside. A string the program builds is decided by
what it is built of: a literal by its characters, `a ++ b` by both, `string_of(c)` by `c != 0`, and
`decimal(n)` by what a numeral is, a word of `-` and the digits, whatever `n` is:

<!-- file docs/book/code/c/numbered.oro -->
```oro
use windows/libloaderapi
use win/print

fn loaded(n ∈ 0..99) {
    name = "kernel" ++ decimal(n) ++ ".dll"
    case libloaderapi.GetModuleHandleA(name) { 'some(m) -> "yes"; 'none -> "no" }
}

export fn main() {
    ignore(print.print_str(loaded(32)))
    ignore(print.print_str(loaded(64)))
}
```

<!-- run windows docs/book/code/c/numbered.oro -->
```
yes
no
```

`GetModuleHandleA` answers an `Option` ([chapter 17](failures.md)): `'some(m)`, the library's handle, or `'none`,
which is how Windows says "no such library", its C `NULL`. The next section is why.

---

## 27.4 A handle is a type of its own

Windows gives a program **handles**: a window, a file, a device context, a menu. A handle is a name
for something Windows holds, and the program never sees the thing itself, only the name. C writes
each kind as a pointer to a struct of its own, which no program ever defines, `struct HWND__ *` for
a window, so that C refuses a window where a device context is wanted. The declarations say the
same, with C's own spelling.

C did not always refuse. In the first Windows every handle was the same 16-bit integer, and a
program that passed a window where a device context was wanted compiled, linked and drew on
whatever that number happened to name. In 1992 the Windows 3.1 development kit added a switch
called `STRICT` that turned each handle into a pointer to its own made-up struct, exactly so
that the C compiler would catch the mix-up. Old programs had to opt in. Whole books were
written on converting to `STRICT`, and the made-up structs are still in the headers:

<!-- part targets/win32/windef.oro -->
```oro
    pub set HWND = host "HWND__*"           // DECLARE_HANDLE(HWND), struct HWND__ * (ADR 0146)
    pub set HDC = host "HDC__*"             // DECLARE_HANDLE(HDC)
```

`host "…"` is [chapter 24](targets.md)'s: a type the host defines, named as the host names it. Two kinds are one
type exactly when their spellings are, so a device context is no window:

<!-- file docs/book/code/c/no-kind.oro -->
```oro
use win/print
use windows/winuser
use windows/windef

fn close(d ∈ windef.HDC) (Int) { winuser.DestroyWindow(d) }

export fn main() { print.print_int(0) }
```

<!-- build windows docs/book/code/c/no-kind.oro -->
```
oro: close: in argument 1 of `windows/winuser`.DestroyWindow: d is `windows/windef`.HDC, but `windows/windef`.HWND is required here
```

**A failed call answers no handle.** `CreateFileA` opens a file and answers its handle, or, when it
cannot, a value that is no handle: `INVALID_HANDLE_VALUE`, all bits 1. That value is the call's
failure, so the declaration says its answer is an `Option`, and which value is the `'none`:

<!-- part targets/win32/fileapi.oro -->
```oro
    pub fn CreateFileA(p ∈ String, a ∈ minwindef.DWORD, s ∈ minwindef.DWORD, sa ∈ Option(ptr), d ∈ minwindef.DWORD, f ∈ minwindef.DWORD, t ∈ Option(winnt.HANDLE)) (r ∈ Option(winnt.HANDLE)) where nulfree(p) ensure p' ↦ _ && t' ↦ _ && r ↦ _ {
        host expr call CreateFileA stdcall lib "kernel32" niche -1
    }
```

`niche -1` names the failure, and `niche NULL` does for a function that fails with `NULL`, as
`CreateWindowExA` does. The program meets it as [chapter 17](failures.md)'s `case`, and so cannot forget it:

<!-- file docs/book/code/c/missing.oro -->
```oro
use win/print
use windows/fileapi
use windows/handleapi

export fn main() {
    case fileapi.CreateFileA("no-such-file.txt", 2^31, 1, 'none, 3, 128, 'none) {
        'some(h) -> {
            ignore(handleapi.CloseHandle(h))
            print.print_str("opened")
        }
        'none -> print.print_str("no such file")
    }
}
```

<!-- run windows docs/book/code/c/missing.oro -->
```
no such file
```

What runs is the comparison a C programmer writes by hand, `h == INVALID_HANDLE_VALUE`, made by the
declaration instead of remembered by each caller.

**A handle that may be absent is an `Option` too.** CreateFileA's last argument is a template file,
which may be `NULL`: the SDK marks it `_In_opt_`, so its set is `Option(winnt.HANDLE)`, and `'none`
is passed as `NULL`. A handle one has is given as it is, and stands for `'some` of itself.
The other way there is no such step: what may be absent is no handle until a `case` has said so.

<!-- file docs/book/code/c/no-optional.oro -->
```oro
use windows/fileapi
use windows/handleapi

export fn main() {
    ignore(handleapi.CloseHandle(fileapi.CreateFileA("no-such-file.txt", 2^31, 1, 'none, 3, 128, 'none)))
}
```

<!-- build windows docs/book/code/c/no-optional.oro -->
```
oro: main, line 5: in argument 1 of `windows/handleapi`.CloseHandle: the argument is a value of Option, a variant, but `windows/winnt`.HANDLE is required here: take it apart with `case … { 'some(x) -> …; 'none -> … }`
```

Every handle parameter the SDK marks `_In_opt_` is an `Option` in its declaration, and none other
is: a test reads the SDK's annotations and holds every declaration to them.

**A program has no addresses.** `CreateFileA`'s fourth argument is a pointer to a struct,
`Option(ptr)`. `ptr` is the set of addresses, and the one thing a program can write there is `'none`:
no function it can call gives it an address, and none takes one. Windows has functions that do, and
the program's own allocator calls them. A program that names one is refused:

<!-- file docs/book/code/c/no-address.oro -->
```oro
use win/print
use windows/heapapi

export fn main() {
    h = heapapi.GetProcessHeap()
    p = heapapi.HeapAlloc(h, 0, 64)
    ignore(heapapi.HeapFree(h, 0, p))
    ignore(heapapi.HeapFree(h, 0, p))
    print.print_str("freed")
}
```

<!-- build windows docs/book/code/c/no-address.oro -->
```
oro: docs/book/code/c/no-address.oro: main: `windows/heapapi`.HeapFree has an address (ptr) as its parameter p, and a program has none (ADR 0084: no load or store without a view). Memory here is a table: lend a buffer `b` or a segment `b[lo:hi]`. A pointer the host does not need is 'none. The address of memory the host keeps is the target's to handle, by a declaration
```

Freeing one block twice corrupts the heap, and nothing in `HeapFree`'s header says whose block `p` is
or whether it is still there. Until December 2026 this program compiled, and Windows stopped it with
`STATUS_HEAP_CORRUPTION`. Memory in a program is a table: `var b := array { … }` made by the program,
lent to a call for as long as it runs ([§27.2](#the-declaration)), and released when nothing reads it. An address Windows
gives and keeps is a kind of its own, as a handle is: `GetCommandLineA` answers a `CommandLine`, which
`lstrlenA` and `lstrcpynA` take and nothing else does.

**A kind may be finer than C's.** To C and to Windows an edit control, a button and a status
bar are all `HWND`. But a message that asks an edit control which line the caret is on means
something else to a tooltip, or nothing, and sending it there can crash the program. So where a
set of functions makes sense for one class of window only, the declarations give that class a
kind of its own. The rich edit control's is `richedit.RICHEDIT`: `richedit.Create(…)` answers an
`Option` of one, every function of `windows/richedit` takes one, and `richedit.window(e)` is the
plain `HWND` for what any window can do (be moved, be given the focus). There is no way back from
an `HWND` to a `RICHEDIT`, since nothing could check it. The same is done for a file search
(a `fileapi.FIND`, which only the target holds: `fileapi.search` opens one, walks it and closes it, below)
and for a block of global memory (`minwindef.HGLOBAL`).

**A handle's one operation is `==`, with a handle of its own kind.** [Chapter 7](integers.md)'s `==` is integer
equality; between two windows it is the windows' own, and between a window and a device context it
is refused:

<!-- file docs/book/code/c/same.oro -->
```oro
use win/print
use windows/winuser
use windows/windef

fn same(a ∈ windef.HWND, b ∈ windef.HWND) (Int) { if a == b { 1 } else { 0 } }

fn compare(w ∈ windef.HWND) {
    case winuser.CreateWindowExA(0, "STATIC", "b", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(v) -> {
            ignore(print.print_int(same(w, w)))
            ignore(print.print_int(same(w, v)))
            ignore(winuser.DestroyWindow(v))
        }
        'none -> ignore(print.print_str("no window"))
    }
    ignore(winuser.DestroyWindow(w))
}

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "a", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> compare(w)
        'none -> ignore(print.print_str("no window"))
    }
}
```

<!-- run windows docs/book/code/c/same.oro -->
```
1
0
```

A window is equal to itself, and not to another window.

---

## 27.5 A struct is a record

Much of Windows takes structs. A rectangle is four `LONG`s, a point two:

<!-- part targets/win32/windef.oro -->
```oro
    pub set RECT = record { left ∈ winnt.LONG, top ∈ winnt.LONG, right ∈ winnt.LONG, bottom ∈ winnt.LONG }
    repr RECT c(left, top, right, bottom)
…
    pub set POINT = record { x ∈ winnt.LONG, y ∈ winnt.LONG }
    repr POINT c(x, y)
```

**`set RECT = record { … }` is [chapter 12](records.md)'s record**, nothing more. **`repr RECT c(left, top, right,
bottom)`** says how C lays it out: those fields, in that order, each where C's rules put it. A
record has no order ([§12.4](records.md#the-order-is-not-part-of-it)); a C struct has one, and this line is where it is stated. The compiler
computes each field's offset and the struct's size from the processor's data model, and a test
asks a C compiler, clang, for the same numbers on the same processor and compares.

`PtInRect` asks whether a point is inside a rectangle:

<!-- file docs/book/code/c/inside.oro -->
```oro
use win/print
use windows/winuser
use windows/windef

export fn main() {
    box ∈ windef.RECT = record { left : 0, top : 0, right : 10, bottom : 5 }
    print.print_int(winuser.PtInRect(box, record { x : 3, y : 4 }))
    print.print_int(winuser.PtInRect(box, record { x : 10, y : 4 }))
    print.print_int(winuser.PtInRect(box, record { x : -1, y : 0 }))
}
```

<!-- run windows docs/book/code/c/inside.oro -->
```
1
0
0
```

(3, 4) is inside. (10, 4) is not: Windows' rectangles include their left and top edges and exclude
their right and bottom, [chapter 14](tables.md)'s half-open ranges again. (−1, 0) is outside on the left.

C's prototype is `BOOL PtInRect(const RECT *lprc, POINT pt)`: the rectangle by its address, the
point *by value*, copied into the call. The declaration writes exactly that:

<!-- part targets/win32/winuser.oro -->
```oro
    pub fn PtInRect(rc ∈ windef.RECT, pt ∈ windef.POINT) (r ∈ minwindef.BOOL) { host expr call PtInRect(&rc, pt) stdcall lib "user32" }
```

`&rc`, the address of a fresh copy of the record, laid out as a `RECT`; `pt`, the value itself.
What each becomes is the processor's business:

<!-- gen windows docs/book/code/c/inside.oro -->
```
…
declare dllimport i32 @PtInRect(ptr, i64)
…
```

<!-- gen windows32 docs/book/code/c/inside.oro -->
```
…
declare dllimport x86_stdcallcc i32 @PtInRect(ptr, ptr byval([8 x i8]) align 4)
…
```

On 64-bit Windows an 8-byte struct by value travels in one register, so the `POINT` is an `i64`.
On 32-bit Windows it is copied onto the stack (`byval`). The same source runs on both:

<!-- run windows32 docs/book/code/c/inside.oro -->
```
1
0
0
```

That is the point of deriving the call. Written by hand, the second form is the one people get
wrong, and the program then reads garbage from the stack.

**A buffer inside a struct is a table field.** Some structs carry a buffer for Windows to fill: a
pointer to it, and beside it how big it is. `MENUITEMINFOA` asks for a menu item's text that way,
`dwTypeData` the buffer and `cch` its size:

<!-- part targets/win32/winuser.oro -->
```oro
    pub set MENUITEMINFOA = record {
        fMask ∈ minwindef.UINT, fType ∈ minwindef.UINT, fState ∈ minwindef.UINT, wID ∈ minwindef.UINT,
        hSubMenu ∈ Option(windef.HMENU), hbmpChecked ∈ Option(windef.HBITMAP), hbmpUnchecked ∈ Option(windef.HBITMAP),
        dwItemData ∈ basetsd.ULONG_PTR, dwTypeData ∈ Array(0..255), hbmpItem ∈ Option(windef.HBITMAP)
    }
    repr MENUITEMINFOA c(cbSize ∈ minwindef.UINT = size, fMask, fType, fState, wID, hSubMenu, hbmpChecked,
        hbmpUnchecked, dwItemData, dwTypeData, cch ∈ minwindef.UINT = len(dwTypeData), hbmpItem)
```

In the record, `dwTypeData` is a table, a value like any other field. The pointer is the layout's
business. `cch` is not in the record at all: the layout writes it as `len(dwTypeData)`, so the size
always matches the buffer. Since `cch` is a `UINT`, the table's length must fit in one, and a table
that might not is refused:

<!-- file docs/book/code/c/no-menu-long.oro -->
```oro
use win/print
use windows/winuser
use windows/errhandlingapi

export fn main() {
    expect 'some(m) = winuser.CreateMenu() else "no menu"
    n = errhandlingapi.GetLastError() * 2
    var item := record { fMask : 64, fType : 0, fState : 0, wID : 0, hSubMenu : 'none,
        hbmpChecked : 'none, hbmpUnchecked : 'none, dwItemData : 0,
        dwTypeData : alloc(array { 0 : k ∈ 0..n }), hbmpItem : 'none }
    print.print_int(winuser.GetMenuItemInfoA(m, 7, 0, item))
}
```

<!-- gen windows docs/book/code/c/no-menu-long.oro -->
```
oro: main, line 11: the claim len(dwTypeData) ∈ 0..2^32-1 is not proven
```

`GetLastError()` is a `DWORD`, so twice it can pass 2³² − 1. With a length the compiler can bound,
the call goes through:

<!-- file docs/book/code/c/menutext.oro -->
```oro
use win/print
use windows/winuser
use windows/fileapi
use windows/processenv

export fn main() {
    expect 'some(m) = winuser.CreateMenu() else "no menu"
    ignore(winuser.AppendMenuA(m, 0, 7, "Open"))
    text = alloc(array { 0 : k ∈ 0..15 })
    var item := record { fMask : 64, fType : 0, fState : 0, wID : 0, hSubMenu : 'none,
        hbmpChecked : 'none, hbmpUnchecked : 'none, dwItemData : 0,
        dwTypeData : text, hbmpItem : 'none }
    ok = winuser.GetMenuItemInfoA(m, 7, 0, item)
    got = item.dwTypeData
    print.print_int(ok)
    print.print_int(len(got))
    expect 'some(out) = processenv.GetStdHandle(4294967285) else "no output"
    (put, w) = fileapi.WriteFile(out, got[0:4])
    ignore(put)
    ignore(w)
    print.print_str("")
    print.print_int(text[0])
}
```

<!-- run windows docs/book/code/c/menutext.oro -->
```
1
16
Open
0
```

The declaration takes the struct `inout`, [chapter 15](state.md)'s mode, so the call writes the `var` it is
given:

<!-- part targets/win32/winuser.oro -->
```oro
    pub fn GetMenuItemInfoA(m ∈ windef.HMENU, item ∈ minwindef.UINT, byPos ∈ minwindef.BOOL, mii ∈ MENUITEMINFOA inout) (r ∈ minwindef.BOOL) { host expr call GetMenuItemInfoA stdcall lib "user32" }
```

Windows writes through a copy of the struct, and the table in it is copied too. Windows writes
`Open` into that copy, and `item.dwTypeData` afterwards is the copy, still 16 bytes long: Windows
writes the bytes and never the length. The program's own `text` is untouched, so its first byte is
still `0`. Reading `got[0:4]` needs no proof beyond that length.
`GetOpenFileNameA` writes the path the person chose into `OPENFILENAMEA`'s buffer the same way.

**An array inside a struct is a table too.** C lets a struct hold an array in its own bytes, with
no pointer. A file search answers with one for each file it finds, the file's name in 260 bytes of the struct,
`CHAR cFileName[260]`. In the record it is a table, and the layout writes C's declarator:

<!-- part targets/win32/minwinbase.oro -->
```oro
    repr WIN32_FIND_DATAA c(dwFileAttributes, ftCreationTime, ftLastAccessTime, ftLastWriteTime, nFileSizeHigh,
        nFileSizeLow, dwReserved0, dwReserved1, cFileName[260], cAlternateFileName[14])
```

<!-- file docs/book/code/c/find.oro -->
```oro
use win/print
use windows/fileapi

// n is how far the text in t goes: to its first zero, or to its end.
fn length(t) { loop i = 0 { i >= len(t) -> i; t[i] == 0 -> i; else -> again(i + 1) } }

// the first file's name: the length of its table and of the text in it; how many files matched
fn first(acc, found) {
    (n, w, k) = acc
    if n == 0 { (1, len(found.cFileName), length(found.cFileName)) } else { (n + 1, w, k) }
}

export fn main() {
    (bad, r) = fileapi.search("C:/Windows/System32/kernel32.d*", (0, 0, 0), first)
    (n, w, k) = r
    if bad != 0 || n == 0 { print.print_int(0 - 1); 0 } else { print.print_int(w); print.print_int(k); 0 }
}
```

<!-- run windows docs/book/code/c/find.oro -->
```
260
12
```

`fileapi.search(pattern, z, step)` is a fold: `step` is given each file's data in turn, starting from `z`. It
answers two things: Windows' error, 0 where every file was given, and the last of the fold. Windows says the end of a
search and a failure in it alike, with a 0, and a fold that kept that to itself would call half a folder the whole. The
search is opened, walked and closed inside it. Windows' own three calls behind it,
FindFirstFileA, FindNextFileA and FindClose, are the target's own, not `pub`: a search used after it is closed crashes the
program, and nothing a program could write would keep it from that. The table is 260 long because the declarator says so,
so reading it up to there needs no check of its own, and the name, `kernel32.dll`, is the 12 bytes before its first zero. Going the other way,
a struct the program fills, the table must be proven exactly as long as the declarator.

**A struct inside a struct, by its address, is the struct.** A header control, the row of titles over a list, is
asked for its place with a struct of two pointers: to the rectangle it may use, which it changes, and to
the place it answers. In C both structs are variables of the caller's, and `HDLAYOUT` holds their
addresses. In the record they are the two structs, and `&` in the layout says the field is an address:

<!-- part targets/win32/commctrl.oro -->
```oro
    pub set HDLAYOUT = record { prc ∈ windef.RECT, pwpos ∈ winuser.WINDOWPOS }
    repr HDLAYOUT c(&prc, &pwpos)
```

<!-- file docs/book/code/c/header.oro -->
```oro
use windows/winuser
use windows/commctrl
use win/print

export fn main() {
    ignore(commctrl.InitCommonControlsEx(record { dwICC : 1 }))
    case winuser.CreateWindowExA(0, "SysHeader32", "", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            var hdl := record {
                prc : record { left : 0, top : 0, right : 200, bottom : 100 },
                pwpos : zero(winuser.WINDOWPOS)
            }
            ignore(commctrl.Layout(w, hdl))
            ignore(winuser.DestroyWindow(w))
            print.print_int(hdl.pwpos.cx)
            print.print_str(if hdl.prc.top == hdl.pwpos.cy { "below the header" } else { "elsewhere" })
        }
        'none -> print.print_str("no header")
    }
}
```

<!-- run windows docs/book/code/c/header.oro -->
```
200
below the header
```

The call lays the two structs out beside the first and writes their addresses into it, and what the
control wrote comes back with `hdl`: the header is as wide as the rectangle, and the rectangle now begins
where the header ends. A program cannot set a wrong address here, because it has none.

**A list of strings inside a struct is a table of them.** The open dialog's filter is pairs, a
description and its pattern: in C, `"All Files\0*.*\0Text\0*.txt\0\0"`, each string followed by its
0 and the list ended by a second 0 in a row ([chapter 10](text.md)'s list). In the record it is the pairs:

<!-- part targets/win32/commdlg.oro -->
```oro
    pub set OPENFILENAMEA = record {
        hwndOwner ∈ Option(windef.HWND), lpstrFilter ∈ Array((String, String)), nFilterIndex ∈ minwindef.DWORD,
        lpstrFile ∈ Array(0..255), lpstrInitialDir ∈ Option(String), lpstrTitle ∈ Option(String),
        Flags ∈ minwindef.DWORD, nFileOffset ∈ minwindef.WORD, nFileExtension ∈ minwindef.WORD,
        lpstrDefExt ∈ Option(String), FlagsEx ∈ minwindef.DWORD
    }
```

The call writes the C form, and each piece must be non-empty and hold no 0, or Windows would read a
different list. An empty description is refused:

<!-- file docs/book/code/c/no-filter.oro -->
```oro
use win/print
use windows/commdlg

export fn main() {
    var o := record { hwndOwner : 'none, lpstrInitialDir : 'none, lpstrTitle : 'none, lpstrDefExt : 'none, lpstrFilter : array { ("", "*.*") },
        nFilterIndex : 0, lpstrFile : alloc(array { 0 : k ∈ 0..259 }),
        Flags : 128, nFileOffset : 0, nFileExtension : 0, FlagsEx : 0 }
    print.print_int(commdlg.GetOpenFileNameA(o))
}
```

<!-- gen windows docs/book/code/c/no-filter.oro -->
```
oro: main, line 8: lpstrFilter requires lpstrFilter[0][0] != "", which is false: lpstrFilter[0] is ("", "*.*")
```

The list is a literal, so the compiler writes it as C reads it, each piece followed by a 0, while
it compiles, and checks each piece against the rule there: `lpstrFilter[0][0]` is the first pair's
description. A list whose pieces are known only when the program runs is written out by a loop
then, and the same rule is a claim on each piece, `lpstrFilter[i][0] != ""`, which the facts about
the pieces must prove.

With both pieces of every pair filled in, it is accepted. This one asks for a dialog template it
never gives, so Windows checks the struct and stops before drawing anything:

<!-- file docs/book/code/c/filter.oro -->
```oro
use win/print
use windows/commdlg

// OFN_ENABLETEMPLATEHANDLE (128) with no template: the dialog fails at once,
// after checking the struct, so this runs without anyone to click
export fn main() {
    var o := record { hwndOwner : 'none, lpstrInitialDir : 'none, lpstrTitle : 'none, lpstrDefExt : 'none,
        lpstrFilter : array { ("All Files", "*.*"), ("Text", "*.txt") },
        nFilterIndex : 0, lpstrFile : alloc(array { 0 : k ∈ 0..259 }),
        Flags : 128, nFileOffset : 0, nFileExtension : 0, FlagsEx : 0 }
    print.print_int(commdlg.GetOpenFileNameA(o))
    print.print_int(commdlg.CommDlgExtendedError())
    print.print_int(len(o.lpstrFilter))
}
```

<!-- run windows docs/book/code/c/filter.oro -->
```
0
8
2
```

Error 8, `CDERR_LOCKRESFAILURE`, is the missing template: the struct's size and layout passed.
`lpstrFilter` is the same two pairs after the call. The field is `const char *`, which C promises not
to write through, so its value is the one the program wrote.

**A pointer that may be `NULL` is an `Option`.** The dialog's owner window, title and starting folder
may each be left out, and `NULL` is how C leaves a pointer out. In the record they are `'none` or
`'some(…)`, [chapter 11](data.md)'s `Option`: `hwndOwner : 'none` above means no owner, and a title would be
`lpstrTitle : 'some("Open a file")`. The call writes `NULL` for `'none` and the string's bytes for
`'some`, which works because no string's bytes are ever at address 0: the one value C cannot
otherwise produce is free to mean "none".

`ShellExecuteExA` starts a program through such a struct, `SHELLEXECUTEINFOA`, with an optional verb,
parameters and folder, and it hands the started process back in a field it writes, `hProcess`, an
optional handle. A `'some` string is a C string like any other, so a 0 inside it is refused:

<!-- file docs/book/code/c/no-option.oro -->
```oro
use win/print
use windows/handleapi
use windows/shellapi

export fn main() {
    var e := record { fMask : 1344, hwnd : 'none, lpVerb : 'none, lpFile : "cmd.exe",
        lpParameters : 'some("/c exit 3\u{0}rm -rf"), lpDirectory : 'none, nShow : 0, hProcess : 'none }
    ignore(shellapi.ShellExecuteExA(e))
    case e.hProcess { 'some(h) -> print.print_int(handleapi.CloseHandle(h)); 'none -> print.print_int(0) }
}
```

<!-- gen windows docs/book/code/c/no-option.oro -->
```
oro: main, line 8: lpParameters requires nulfree("/c exit 3\x00rm -rf"), which is false here
```

Without it, `cmd.exe` runs hidden, exits with 3, and the program reads the code through the handle
Windows wrote into the struct:

<!-- file docs/book/code/c/shellexec.oro -->
```oro
use win/print
use windows/shellapi
use windows/synchapi
use windows/processthreadsapi
use windows/handleapi

// SEE_MASK_NOCLOSEPROCESS | SEE_MASK_NOASYNC | SEE_MASK_FLAG_NO_UI, 1344:
// hand back the started process; nShow 0 starts it hidden
export fn main() {
    var e := record { fMask : 1344, hwnd : 'none, lpVerb : 'none, lpFile : "cmd.exe",
        lpParameters : 'some("/c exit 3"), lpDirectory : 'none, nShow : 0, hProcess : 'none }
    print.print_int(shellapi.ShellExecuteExA(e))
    case e.hProcess {
        'some(h) -> {
            print.print_int(synchapi.WaitForSingleObject(h, 10000))
            (code, ok) = processthreadsapi.GetExitCodeProcess(h)
            ignore(ok)
            print.print_int(code)
            ignore(handleapi.CloseHandle(h))
        }
        'none -> ignore(print.print_str("no process"))
    }
}
```

<!-- run windows docs/book/code/c/shellexec.oro -->
```
1
0
3
```

After the call `e.hProcess` is read back from the struct: `NULL` is `'none`, anything else `'some(h)`.
Without the mask's `NOCLOSEPROCESS` Windows writes nothing there, and the same program prints
`no process`.

### A struct C answers

So far a struct went *in*, by its address. C also lets a function *return* one, whole, and the
best known such function in the standard library is a division.

In the C of 1989, `-17 / 5` had two right answers. A compiler could round the quotient toward zero and say
−3, or downward and say −4, whichever the machine's divide instruction did, and the remainder followed. A
program that had to know called `div`, which was added for that: it always rounds toward zero, and since
a divide instruction usually makes the quotient and the remainder together, it hands back both, in a struct.
(Ten years later the standard fixed `/` to round toward zero as well, and `div` has been a curiosity
since.) It is in the C library of every Windows, and nothing in the target's files declares it. A folder and a file do, as [§24.3](targets.md#writing-one) did for Go's clock:

<!-- file docs/book/code/c/crt/windows.oro -->
```oro
provides windows crt {
    use llvm
    pub set Div = record { quot ∈ -2^31..2^31-1, rem ∈ -2^31..2^31-1 }
    repr Div c(quot, rem)
    pub set LLDiv = record { quot ∈ -2^63..2^63-1, rem ∈ -2^63..2^63-1 }
    repr LLDiv c(quot, rem)
    pub fn div(a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1) (Div) pure where b != 0 { host expr call div(a, b) lib "ucrtbase" }
    pub fn lldiv(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (LLDiv) pure where b != 0 { host expr call lldiv(a, b) lib "ucrtbase" }
    pub fn sqrtf(x ∈ llvm.float) (llvm.float) pure { host expr call sqrtf(x) lib "ucrtbase" }
}
```

`Div` is C's `div_t`, two `int`s, and `LLDiv` is `lldiv_t`, two `long long`s. The result's set is the
record, and that is all that says a struct comes back. The `where` is the C standard's own sentence: a
division by zero is undefined, which in practice is a crash. And both are `pure`: the same two numbers
in, the same two out, and nothing else touched. Below, one of them answers by writing into memory the
caller lends it, and it is pure all the same. `pure` is said of the function as a program sees it, and
how the answer travels is the processor's business.

<!-- file docs/book/code/c/no-div.oro -->
```oro
use crt
use win/print

export fn main() {
    d = crt.div(17, 0)
    print.print_int(d.quot)
}
```

<!-- build windows docs/book/code/c/no-div.oro -->
```
oro: main, line 5: crt.div's `where` is false at a call: crt.div requires b != 0, which is false, with b = 0
```

<!-- file docs/book/code/c/div.oro -->
```oro
use crt
use win/print

export fn main() {
    d = crt.div(17, 5)
    print.print_int(d.quot)
    print.print_int(d.rem)
    e = crt.div(-17, 5)
    print.print_int(e.quot)
    print.print_int(e.rem)
    w = crt.lldiv(10^18, 7)
    print.print_int(w.quot)
    print.print_int(w.rem)
}
```

<!-- run windows docs/book/code/c/div.oro -->
```
3
2
-3
-2
142857142857142857
1
```

The answer is a record like any other: `d.quot`, `d.rem`. How it travelled is another matter, and the
two calls did it two ways:

<!-- gen windows docs/book/code/c/div.oro -->
```llvm
declare dllimport i64 @div(i32, i32)
…
declare dllimport void @lldiv(ptr sret([16 x i8]) align 8, i64, i64)
```

A `div_t` is eight bytes, and on this processor a struct of one, two, four or eight bytes comes back in
a register, as if it were one integer: `div` answers an `i64` with the quotient in its low half. An
`lldiv_t` is sixteen, too many, so the *caller* makes room and passes its address as a hidden first
argument, and the function answers nothing. That is the processor's rule, the same one [§27.2](#the-declaration) said nobody
writes, and both declarations above are one line of the same shape. In C the rule is equally invisible,
until someone declares the function by hand with the wrong size.

### C's `float`

The third declaration takes and answers a `float`, [chapter 9](numbers.md)'s `num.F32`. Its sets are not written
`num.F32`, though. They are `llvm.float`, the *host's* float, which is a little larger: C's `float` also holds NaN
and the two infinities, which are no numbers ([§24.7](targets.md#what-else-a-target-says)). Every `num.F32` is an `llvm.float`, so a number
goes in as it is. What comes out may be no number, and is read as [chapter 24](targets.md) read Go's double.

First what is owed going in:

<!-- file docs/book/code/c/no-root.oro -->
```oro
use crt

export fn main() {
    ignore(crt.sqrtf(0.1))
}
```

<!-- build windows docs/book/code/c/no-root.oro -->
```
oro: main, line 4: crt.sqrtf's parameter x is declared in float(2, 24, -126, 127), and 0.1 is not in it
```

A tenth is not a float ([§9.11](numbers.md#doubles)). C would narrow it and call. Here the program says the rounding, or gives
a number that needs none:

<!-- file docs/book/code/c/root.oro -->
```oro
use crt
use double
use io
use num

fn show(x) () {
    case num.of_double(x) {
        'some(y) -> io.print_line(double.decimal(y))
        'none -> io.print_line("no number")
    }
}

export fn main() {
    show(crt.sqrtf(2))
    show(crt.sqrtf(round(num.F32, 0.1)))
    show(crt.sqrtf(-1))
}
```

<!-- run windows docs/book/code/c/root.oro -->
```
1.4142135381698608
0.3162277638912201
no number
```

The first line is the float nearest to √2, printed with a double's digits. The third is C's answer to the
root of −1, a NaN, which `num.of_double` turned into `'none`: it reads C's `float` as it reads C's `double`.

And here is where a float is four bytes. In the program it was a double all along ([§9.11](numbers.md#doubles)), and at the
call, and only there, it is narrowed and widened again:

<!-- gen windows docs/book/code/c/root.oro -->
```llvm
declare dllimport float @sqrtf(float)
…
  %.c1 = fptrunc double 0x4000000000000000 to float
  %.c2 = call float @sqrtf(float %.c1)
  %v1 = fpext float %.c2 to double
```

`fptrunc` of a number that is a float loses nothing, which is what the refusal above protected, and
`fpext` never loses anything. A field of a struct is the same: declare it `llvm.float` and it is four
bytes in the layout, a `num.F32` going in and something to read coming out.

### A table is C's array

C has no table. A function that takes many of something takes the address of the first and a count,
`const POINT *pptl, int cPoint`, and trusts the two to agree. [§27.2](#the-declaration) made the pair one table, and every
table since has been a table of bytes. It need not be. A table whose elements are of a C type is
already what C calls an array of them: the same elements, one after another, each at C's width.

The function to try it on makes a *region*. A region is how Windows describes an area that need not
be a rectangle, to draw only inside it or to give a window its shape, and `CreatePolygonRgn` makes
one from a polygon's corners. `PtInRegion` then answers whether a point lies in it. The question is
older than Windows. In August 1962 the *Communications of the ACM* printed M. Shimrat's Algorithm
112, *Position of point relative to polygon*: go along the horizontal line through the point, and
flip a yes-or-no at each side of the polygon it crosses. Richard Hacker's certification of it, with
a correction, was printed that December: the first printed answer needed a second.

The target declares `CreatePolygonRgn` over a table of `POINT`s:

<!-- part targets/win32/wingdi.oro -->
```oro
    pub fn CreatePolygonRgn(pptl ∈ Array(windef.POINT), iMode ∈ minwindef.INT) (r ∈ Option(minwindef.HRGN)) where len(pptl) <= 2^31-1 ensure pptl' == pptl && pptl' ↦ _ && r ↦ _ { host expr call CreatePolygonRgn(pptl, len(pptl), iMode) stdcall lib "gdi32" niche NULL }
```

`pptl ∈ Array(windef.POINT)` is C's `const POINT *`, and where C wants the count, the call gives the
table's length, so a program has no count to get wrong. This section wants to show a wrong count
refused, so its own declaration keeps the count a parameter, as C has it. A folder and a file of our
own, as `crt` was made above:

<!-- file docs/book/code/c/region/windows.oro -->
```oro
provides windows region {
    use windows/minwindef
    use windows/windef
    pub fn polygon(corners ∈ Array(windef.POINT), n ∈ minwindef.INT, mode ∈ minwindef.INT) (r ∈ Option(minwindef.HRGN)) where 2 <= n && n <= len(corners) && 1 <= mode && mode <= 2 ensure corners' == corners && corners' ↦ _ && r ↦ _ { host expr call CreatePolygonRgn(corners, n, mode) stdcall lib "gdi32" niche NULL }
    pub fn holds(rg ∈ minwindef.HRGN, x ∈ minwindef.INT, y ∈ minwindef.INT) (r ∈ minwindef.BOOL) ensure rg' ↦ _ { host expr call PtInRegion(rg, x, y) stdcall lib "gdi32" }
    pub fn close(rg ∈ minwindef.HRGN) (r ∈ minwindef.BOOL) where rg ↦ _ { host expr call DeleteObject(rg) stdcall lib "gdi32" }
}
```

`len(corners)` counts points, not bytes, and `n <= len(corners)` is the agreement C leaves to the
programmer. The rest has been met: the corners are as they were after the call and Windows keeps
nothing of them, and a region is given, `r ↦ _`, which `close` takes ([§27.9](#text-from-windows)). C's header says nothing
of that: it is on the page of `CreatePolygonRgn`, and the target's line above says it too.

First the count that C would have believed:

<!-- file docs/book/code/c/no-corner.oro -->
```oro
use region
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case region.polygon(corners, 4, 1) {
        'some(r) -> ignore(region.close(r))
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- build windows docs/book/code/c/no-corner.oro -->
```
oro: main, line 6: region.polygon's `where` is false at a call: region.polygon requires n <= len(corners), which is false, with corners = a table, n = 4
```

In C this call builds, and the fourth corner is whatever lies after the third. With three:

<!-- file docs/book/code/c/triangle.oro -->
```oro
use region
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case region.polygon(corners, 3, 1) {
        'some(r) -> {
            print.print_int(region.holds(r, 2, 2))
            print.print_int(region.holds(r, 8, 8))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- run windows docs/book/code/c/triangle.oro -->
```
1
0
```

(2, 2) is in the triangle and (8, 8) is not. And this is what Windows was handed:

<!-- gen windows docs/book/code/c/triangle.oro -->
```llvm
@orotbl8c0823c995eb3f57_i32 = private unnamed_addr constant { i64, [6 x i32] } { i64 6, [6 x i32] [i32 0, i32 0, i32 10, i32 0, i32 0, i32 10] }, align 8
…
declare dllimport ptr @CreatePolygonRgn(ptr, i32, i32)
…
  %.agg1 = call { i64, ptr } @c_region_polygon(i64 3, i64 1)
…
define internal { i64, ptr } @c_region_polygon(i64 range(i64 3, 4) %v0, i64 range(i64 1, 2) %v1) #0 {
…
  %.c1 = getelementptr inbounds i8, ptr @orotbl8c0823c995eb3f57_i32, i64 8
  %.c2 = trunc i64 %v0 to i32
  %.c3 = trunc i64 %v1 to i32
  %v17 = call ptr @CreatePolygonRgn(ptr %.c1, i32 %.c2, i32 %.c3)
```

Six 32-bit integers, an x and a y three times over: C's `POINT[3]`. The address given is eight bytes
in, past the length that the program keeps in front of every table and C knows nothing of. The
declaration is a function of its own here, `c_region_polygon`, as [chapter 1](tour.md) said a definition may be
in a program of some size. `main` calls it with the count 3 and the mode 1, and its header says, in
LLVM's half-open ranges, that this program gives it no other.

One thing happened on the way. A program holds a table of records as its parts, one table for each
([§14.11](tables.md#lists-records-and-grids-from-tables)): here a table of x's and a table of y's. C wants each point's two numbers side by side, in
the order the layout says, `repr POINT c(x, y)`. So the parts are laid side by side for the call.
This table was written out, and was laid out while compiling, into the constant above. One that is
computed is laid out at the call, in one pass, and the copy is given back after a call that keeps
nothing. A table of plain integers or of floats has nothing to lay out, and is given where it
stands.

**A part of a table** is given the same way, as [§27.2](#the-declaration)'s two parts of one buffer were:

<!-- file docs/book/code/c/two-triangles.oro -->
```oro
use region
use win/print

fn inside(corners, x, y) () {
    case region.polygon(corners, 3, 1) {
        'some(r) -> {
            print.print_int(region.holds(r, x, y))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}

export fn main() {
    two = array {
        record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 },
        record { x : 20, y : 20 }, record { x : 30, y : 20 }, record { x : 20, y : 30 }
    }
    inside(two[0:3], 22, 22)
    inside(two[3:6], 22, 22)
}
```

<!-- run windows docs/book/code/c/two-triangles.oro -->
```
0
1
```

`two[3:6]` is the address of the fourth point, three points long, and `n <= len(corners)` is asked of
the part.

**Which points are inside** is less plain than a triangle makes it look, which is what the third
argument is for. Draw a five-pointed star without lifting the pen, and ask about its centre:

<!-- file docs/book/code/c/star.oro -->
```oro
use region
use win/print

fn centre(corners, mode) () {
    case region.polygon(corners, len(corners), mode) {
        'some(r) -> {
            print.print_int(region.holds(r, 0, 0))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}

export fn main() {
    // a five-pointed star, drawn without lifting the pen
    star = array {
        record { x : 0, y : -100 }, record { x : 59, y : 81 }, record { x : -95, y : -31 },
        record { x : 95, y : -31 }, record { x : -59, y : 81 }
    }
    centre(star, 1)   // ALTERNATE
    centre(star, 2)   // WINDING
}
```

<!-- run windows docs/book/code/c/star.oro -->
```
0
1
```

The same five corners, and the centre is outside one region and inside the other. Mode 1 counts
crossings: a line from the centre outward crosses the outline twice, an even number, so the centre
is out. Mode 2 counts turns: the outline goes twice round the centre, which is not zero, so it is in.
The points of the star are in under both.

**With the target's own declarations** the triangle needs no folder, and there is no count to give:

<!-- file docs/book/code/c/own-region.oro -->
```oro
use windows/wingdi
use windows/windowsx
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case wingdi.CreatePolygonRgn(corners, 1) {
        'some(r) -> {
            print.print_int(wingdi.PtInRegion(r, 2, 2))
            print.print_int(wingdi.PtInRegion(r, 8, 8))
            ignore(windowsx.DeleteRgn(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- run windows docs/book/code/c/own-region.oro -->
```
1
0
```

The count C is handed is `len(corners)`, by the line shown at the start. `windowsx.DeleteRgn` is the
SDK's own name for `DeleteObject` of a region, from its header `windowsx.h`. And it is asked for, by
the line's `r ↦ _`. Leave it out:

<!-- file docs/book/code/c/no-region-kept.oro -->
```oro
use windows/wingdi
use windows/windowsx
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case wingdi.CreatePolygonRgn(corners, 1) {
        'some(r) -> ignore(print.print_int(wingdi.PtInRegion(r, 2, 2)))
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- build windows docs/book/code/c/no-region-kept.oro -->
```
oro: main: what `windows/wingdi`.CreatePolygonRgn gives is not given up on every path: region.close or `windows/windowsx`.DeleteRgn or `windows/wingdi`.DeleteObject or `windows/winuser`.GetDCEx or `windows/winuser`.SetWindowRgn takes it, `where p ↦ _` (ADR 0261)
```

A region is one of the objects Windows draws with, and so are a pen, a brush, a font, a bitmap and a
palette. A program that makes one owes its `DeleteObject`, on every path and once. C builds the
program that forgets, and one that forgets at each repaint stops drawing after some hours, when
Windows, which allows a process ten thousand of them, gives it no more.

**A table of floats** goes the same way, and brings the section before with it. Direct2D, the
drawing library of Windows since Windows 7, keeps a move of the plane, a turn, a stretch or a slide,
as six floats. C declares the six as a struct, `D2D1_MATRIX_3X2_F`; six fields of one type have no
gaps between them, so they are also a table of six. Two of the library's helpers need no window. One
answers whether a move can be undone, and one makes a turn:

<!-- file docs/book/code/c/d2d/windows.oro -->
```oro
provides windows d2d {
    use llvm
    use windows/minwindef
    pub set Point = record { x ∈ llvm.float, y ∈ llvm.float }
    repr Point c(x, y)
    pub fn invertible(m ∈ Array(llvm.float)) (r ∈ minwindef.BOOL) where len(m) == 6 ensure m' == m && m' ↦ _ { host expr call D2D1IsMatrixInvertible(m) stdcall lib "d2d1" }
    pub fn rotation(angle ∈ llvm.float, centre ∈ Point, m ∈ Array(llvm.float) inout) () where len(m) == 6 { host stmt call D2D1MakeRotateMatrix(angle, centre, m) stdcall lib "d2d1" }
}
```

The elements are `llvm.float`, the host's float. Going in, a number that is a float is given as it
is, and whole numbers are floats. But *where* the whole numbers are matters:

<!-- file docs/book/code/c/no-whole.oro -->
```oro
use d2d
use win/print

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    m[0] := 1
    m[3] := 1
    ignore(print.print_int(d2d.invertible(m)))
}
```

<!-- build windows docs/book/code/c/no-whole.oro -->
```
oro: main, line 8: in argument 1 of d2d.invertible: m is Array(Int), but Array(llvm.float) is required here: it is held as whole numbers, which is what the program stores in it or compares it with, and a table of them as the host's floats is `array { round(num.F32, m[i]) : i ∈ 0..len(m) - 1 }`
```

A `var` is storage ([chapter 15](state.md)), and its six integers are already there, at an integer's width. To
hand C floats, another table would have to be made, and the language makes no table the program did
not write. A table that is *written*, entry by entry or by a rule, is still a function ([chapter 14](tables.md)),
and its values are taken for the floats they are:

<!-- file docs/book/code/c/invertible.oro -->
```oro
use d2d
use win/print

export fn main() {
    print.print_int(d2d.invertible(array { 1, 0, 0, 1, 0, 0 }))
    print.print_int(d2d.invertible(array { 1, 2, 2, 4, 0, 0 }))
    print.print_int(d2d.invertible(array { 0.5, 0, 0, 0.25, 30, 40 }))
}
```

<!-- run windows docs/book/code/c/invertible.oro -->
```
1
0
1
```

The first moves nothing, and can be undone. The second sends every point onto one line (1 × 4 − 2 ×
2 is 0), and no move brings a line back to a plane. The third halves, quarters and slides. A half
and a quarter are floats. A tenth is not, as it was not at `sqrtf`:

<!-- file docs/book/code/c/no-tenth.oro -->
```oro
use d2d
use win/print

export fn main() {
    ignore(print.print_int(d2d.invertible(array { 0.1, 0, 0, 1, 0, 0 })))
}
```

<!-- build windows docs/book/code/c/no-tenth.oro -->
```
oro: main, line 5: 0.1 is not a double, and a numeral is exact (ADR 0086): no representation holds it at a double; round it, `round(F64, 0.1)`, or `round(num.F32, 0.1)` in a table given where the host reads llvm.float
```

The second of the two is this table's, and the program says which float it means:

<!-- file docs/book/code/c/tenth.oro -->
```oro
use d2d
use num
use win/print

export fn main() {
    ignore(print.print_int(d2d.invertible(array { round(num.F32, 0.1), 0, 0, 1, 0, 0 })))
}
```

<!-- run windows docs/book/code/c/tenth.oro -->
```
1
```

**What C writes** is the other direction, and the reason the set is the host's. `rotation` takes
its table `inout`, [chapter 15](state.md)'s mode, and C fills it. The first thing a program would do with it then
is read an entry:

<!-- file docs/book/code/c/no-read.oro -->
```oro
use d2d
use double
use io

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    d2d.rotation(90, record { x : 0, y : 0 }, m)
    io.print_line(double.decimal(m[1]))
}
```

<!-- build windows docs/book/code/c/no-read.oro -->
```
oro: main, line 8: double.decimal's x: m[1] is the host's llvm.float, which may be NaN or an infinity and is no number until it is read as one: `num.of_double` of the entry, or `num.numbers` of the whole table, each an Option (ADR 0322)
```

From the call on, `m` is a table of C's floats, whatever it held first, and C's floats may be no
numbers. Each is read as the section before read one, `num.of_double(m[1])`, or the whole table at
once by `num.numbers(S, t)`, which answers `'some(t)`, a table of numbers of S with nothing left to
ask, or `'none` where one of them is no number:

<!-- file docs/book/code/c/turn.oro -->
```oro
use d2d
use double
use io
use num

fn show(m) () {
    case num.numbers(num.F32, m) {
        'some(t) -> loop i = 0, s = "" {
            i < len(t) -> again(i + 1, s ++ " " ++ double.decimal(t[i]))
            else -> io.print_line(s)
        }
        'none -> io.print_line(" one of them is no number")
    }
}

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    d2d.rotation(90, record { x : 0, y : 0 }, m)
    show(m)
    d2d.rotation(90, record { x : 10, y : 0 }, m)
    show(m)
    d2d.rotation(180, record { x : 2^127, y : 0 }, m)
    show(m)
}
```

<!-- run windows docs/book/code/c/turn.oro -->
```
 0 1 -1 0 0 0
 0 1 -1 0 10 -10
 one of them is no number
```

The first line is a quarter turn: 0, 1, −1, 0, and nothing to slide. The second is the same turn
about the point (10, 0), which is a turn and a slide of (10, −10). The third is a half turn about a
point 2¹²⁷ to the right. Its slide would be 2¹²⁸, which is past every float, and what C wrote there
is no number. C would have gone on drawing with it.

**A table of structs that C writes** goes as the floats did. A device context keeps an origin, the
place on the device where its point (0, 0) lands, and `LPtoDP` says where a list of points lands by
writing over them. Its line in the target:

<!-- part targets/win32/wingdi.oro -->
```oro
    pub fn LPtoDP(hdc ∈ windef.HDC, lppt ∈ Array(windef.POINT) inout) (r ∈ minwindef.BOOL) where len(lppt) <= 2^31-1 ensure hdc' ↦ _ { host expr call LPtoDP(hdc, lppt, len(lppt)) stdcall lib "gdi32" }
```

`lppt ∈ Array(windef.POINT) inout` is C's `POINT *` that is written through. The table is lent for
the call and is the program's again after it, changed. So it has to be one that can change, a `var`,
and a table that is a value is refused:

<!-- file docs/book/code/c/no-lent-table.oro -->
```oro
use windows/wingdi
use win/print

export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(dc) -> {
            (was, ok) = wingdi.SetViewportOrgEx(dc, 100, 50)
            corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
            ignore(wingdi.LPtoDP(dc, corners))
            ignore(print.print_int(corners[1].x))
            ignore(print.print_int(corners[2].y))
            ignore(wingdi.DeleteDC(dc))
        }
        'none -> ignore(print.print_str("no context"))
    }
}
```

<!-- build windows docs/book/code/c/no-lent-table.oro -->
```
oro: main, line 9: argument 2 of `windows/wingdi`.LPtoDP is a buffer it is lent, and takes a `var`; a table is none
```

With `var`:

<!-- file docs/book/code/c/moved.oro -->
```oro
use windows/wingdi
use win/print

export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(dc) -> {
            (was, ok) = wingdi.SetViewportOrgEx(dc, 100, 50)
            var corners := array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
            ignore(wingdi.LPtoDP(dc, corners))
            ignore(print.print_int(corners[1].x))
            ignore(print.print_int(corners[2].y))
            ignore(wingdi.DeleteDC(dc))
        }
        'none -> ignore(print.print_str("no context"))
    }
}
```

<!-- run windows docs/book/code/c/moved.oro -->
```
110
60
```

The context here is one that nobody sees: `CreateCompatibleDC`, given no context to be like, makes
one in memory that is like the screen's. Its origin is moved to (100, 50), and the three corners come back moved by
as much. For the call the table was laid out as three `POINT`s side by side, as C has them, and after
it each was read back into its record. `SetViewportOrgEx` answers the origin that was, a struct C
answers, which this program does not read.

The last line is owed. What `CreateCompatibleDC` gives is a `wingdi.MADEDC`, a context the program
made, drawn on as any `HDC` and ended by `DeleteDC`. Leave that line out and the program is refused
in the words the region's was, *what `windows/wingdi`.CreateCompatibleDC gives is not given up on
every path*; write it twice and it is refused as *given up again*.

---

## 27.6 One function, many messages

A window control is talked to through one function, `SendMessageA(window, message, w, l)`: the
message is a number, and what `w` and `l` mean depends on it. For the message 1076, `EM_EXGETSEL`,
`l` is the address of a `CHARRANGE`, which the control fills with the selection. For 186,
`EM_GETLINECOUNT`, both are 0 and the answer is the result. One C function, a different signature
for every message, all erased to integers.

The two parameters' names are a fossil. In the Windows of 1985 the first was a 16-bit *word* and
the second a 32-bit *long*, so they were called `wParam` and `lParam`, and their types `WPARAM`
and `LPARAM`. Both grew to 32 bits in 1993 and to 64 in 2005, the word is as long as the long,
and every Windows program still writes the names, because forty years of code and documentation
does.

So each message is a declaration of its own, named for the message, calling `SendMessageA` at a
constant:

<!-- part targets/win32/richedit.oro -->
```oro
    pub fn ExGetSel(w ∈ RICHEDIT) (cr ∈ CHARRANGE, r ∈ minwindef.LRESULT) {
        host expr call SendMessageA(w, 1076, 0, &cr) stdcall lib "user32"
    }
```

The constant 1076 is checked against C's type at that position, a `UINT`, and `&cr`, a `CHARRANGE`
the control fills, is converted to the integer C's `LPARAM` is. Every message prints the same
`SendMessageA`, so the program links against one function however many messages it sends. Here is
a text editor's status line, "Ln 2, Col 5", worked out as
[TinyRetroPad](https://github.com/plummersSoftwareLLC/TinyRetroPad), a Notepad-style editor written
in assembly, works it out:

<!-- file docs/book/code/c/status.oro -->
```oro
use win/print
use windows/winuser
use windows/windef
use windows/libloaderapi
use windows/richedit

fn digits(n ∈ 0..2^31-1) (String) {
    loop i = 0, v = n, s = "" {
        i < 10 && (i < 1 || v > 0) -> again(i + 1, v / 10, string_of(48 + v % 10) ++ s)
        else -> s
    }
}

fn status(h ∈ richedit.RICHEDIT) (Bool) {
    (cr, r) = richedit.ExGetSel(h)
    ignore(r)
    line = richedit.ExLineFromChar(h, cr.cpMax)
    case {
        line >= 0 && line < 2^31 - 1 -> {
            start = richedit.LineIndex(h, line)
            case {
                start >= 0 && start < 2^31 && cr.cpMax >= start && cr.cpMax - start < 2^31 - 1 ->
                    print.print_str("Ln " ++ digits(line + 1) ++ ", Col " ++ digits(cr.cpMax - start + 1))
                else -> print.print_str("no column")
            }
        }
        else -> print.print_str("no line")
    }
}

export fn main() {
    ignore(libloaderapi.LoadLibraryA("Msftedit.dll"))
    case richedit.Create(0, "", 4, 0, 0, 200, 100, 'none) {
        'some(h) -> {
            ignore(winuser.SetWindowTextA(richedit.window(h), "first line\nsecond line"))
            ignore(richedit.ExSetSel(h, record { cpMin : 15, cpMax : 15 }))
            ignore(status(h))
            ignore(print.print_int(richedit.GetLineCount(h)))
            ignore(richedit.ReplaceSel(h, 1, "X"))
            status(h)
        }
        'none -> print.print_str("no control")
    }
}
```

<!-- run windows docs/book/code/c/status.oro -->
```
Ln 2, Col 5
2
Ln 2, Col 6
```

The program creates a Rich Edit control (the one WordPad was built on), puts two lines of text in
it, and places the caret at character 15: the fifth character of the second line, since the first
line and its line break are 11. Then it asks three questions, each a message: where is the
selection (`ExGetSel`), which line holds that character (`ExLineFromChar`), where does that line
start (`LineIndex`). The column is the difference. Inserting an `X` there moves the caret one
right.

The guards around each answer are the price of C's types. An `LRESULT` is a full 64-bit integer,
so `line + 1` could leave the word, and the control in fact counts in 32-bit `LONG`s. The guards say
so, once, and then the arithmetic is proven.

---

### Which messages a program may send

If every message is a declaration of its own, what is `SendMessageA` itself for? For the
messages that are the *program's* own. Windows sets aside the numbers from 32768 to 49151 for a
program to use between its own windows, with whatever meaning it likes, and those are the
numbers `SendMessageA` and `PostMessageA` accept here:

<!-- part docs/book/code/c/no-send.oro -->
```oro
            ignore(winuser.SendMessageA(h, 12, 0, 1234567))
```

<!-- build windows docs/book/code/c/no-send.oro -->
```
oro: main, line 24: `windows/winuser`.SendMessageA requires 12 >= 32768, which is false here
```

Message 12 is `WM_SETTEXT`, *here is your new title, at this address*, and the program above
sent it with the address 1234567. Until December 2026 that compiled, and the window read its
title from wherever 1234567 happened to be. The parameters `w` and `l` are two integers, and for
most of Windows' own messages one of them is secretly an address. A declaration named for the
message knows which, and takes a string or a struct there. The bare function cannot know, so it
is kept to the range where the two integers are only integers.

## 27.7 A function Windows calls

A window receives its messages by calling a function the program gives it: the *window
procedure*. Every Windows program with a window has one. It is the one place in this book where a
function survives to run time ([chapter 2](fn.md) said a function may not outlive staging), and the
exception is narrow:

<!-- file docs/book/code/c/window.oro -->
```oro
use win/print
use windows/winuser
use windows/windef
use windows/minwindef

set S = record { clicks ∈ 0..1000 }

fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    c = s.clicks
    case {
        m == 32769 && c < 1000 -> { s.clicks := c + 1; 0 }
        m == 32770 -> { winuser.PostQuitMessage(c); 0 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}

export fn main() {
    var s := record { clicks : 0 }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroWndProc" }
    a = winuser.RegisterClassA(wc)
    case winuser.CreateWindowExA(0, "OroWndProc", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            ignore(winuser.PostMessageA('some(h), 32769, 0, 0))
            ignore(winuser.PostMessageA('some(h), 32769, 0, 0))
            ignore(winuser.PostMessageA('some(h), 32769, 0, 0))
            ignore(winuser.PostMessageA('some(h), 32770, 0, 0))
            loop n = 0, quit = 0 - 1 {
                quit >= 0 -> { ignore(print.print_int(quit)); ignore(print.print_int(s.clicks)) }
                n > 1000 -> ()
                else -> {
                    (msg, r) = winuser.GetMessageA('none, 0, 0)
                    ignore(winuser.TranslateMessage(msg))
                    ignore(winuser.DispatchMessageA(msg))
                    again(n + 1, if r > 0 { 0 - 1 } else { if msg.wParam < 1000 { msg.wParam } else { 1000 } })
                }
            }
        }
        'none -> ignore(print.print_str("no window"))
    }
}
```

<!-- run windows docs/book/code/c/window.oro -->
```
3
3
```

The program registers a window class whose `lpfnWndProc` field is a `fn`, creates a window of that
class, and posts four messages to it: 32769 three times (a "click", a message number of its own) and
32770 once ("quit"). Then it runs the *message loop*, the heart of every Windows program:
`GetMessageA` takes the next message, `DispatchMessageA` calls the window procedure with it. Each
click adds one to `s.clicks`; quit posts the count, and the loop prints it twice, once as Windows
returned it and once from `s` itself.

What makes this possible, and safe:

- **The `fn` at `lpfnWndProc` becomes a function of its own**, compiled with the calling convention
  Windows uses for window procedures, which the target states as part of the field's set. It is
  the one place a λ is allowed to reach the host, because the field's set says it is a window
  procedure.
- **Its state is `var s` in `main`'s block**, and the `fn` reads and writes it through `step`'s
  `inout` ([chapter 15](state.md)). The cell lives as long as the block, and the block holds the message loop,
  so every message Windows delivers arrives while `s` exists. Windows may even call the procedure
  again from inside itself (some messages are sent, not posted), and each call reads the state the
  last one left.
- **`step` is an ordinary function**, checked as every other: `c < 1000` is what keeps `c + 1` in
  `clicks`'s set.

### What comes with a message

Sending is one direction. In the other, Windows hands the window procedure a message whose `l`
is an address, and the procedure must read there: a notification from a control says *the
details are in a struct, here*. A program has no addresses ([§27.4](#a-handle-is-a-type-of-its-own)), so something has to license
that read, and it is a sentence in the procedure's header:

<!-- part docs/book/code/c/notify.oro -->
```oro
fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) where winuser.message(m, w, l) {
    c = s.clicks
    case {
        m == 32769 && c < 1000 -> { s.clicks := c + 1; 0 }
        m == 32770 -> { winuser.PostQuitMessage(c); 0 }
        m == 78 -> { n = winuser.Notify(m, w, l); if n.code == 0 { 0 } else { 1 } }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
```

`winuser.message(m, w, l)` is declared in the target with no body. Nothing computes it. It
stands for a fact only Windows can give: *these three values are a message as Windows delivers
one.* `WNDPROC`, the set of functions Windows may be handed, says its arguments satisfy it, and
a procedure states it in its own header to use it.

`winuser.Notify(m, w, l)` is the struct at `l`, and its declaration asks two things: that fact,
and `m == 78`, the number of the message that carries a notification. The arm's guard gives the
second. Read at a number of the program's own instead of the `l` that came with the message:

<!-- build windows docs/book/code/c/no-notify.oro -->
```
oro: main, line 22: the `windows/winuser`.WNDPROC at its field: oro-main~1~cb, line 13: `windows/winuser`.Notify requires `windows/winuser`.message(m, w, 1234567) == 1, which does not follow here
```

The fact is about the triple Windows delivered, and `(m, w, 1234567)` is another triple. Or
keep `l` and read under the wrong message number, 79 for 78, which is the mistake real window
procedures make:

<!-- build windows docs/book/code/c/no-notify-number.oro -->
```
oro: main, line 22: the `windows/winuser`.WNDPROC at its field: oro-main~1~cb, line 13: `windows/winuser`.Notify's `where` is false at a call: `windows/winuser`.Notify requires m == 78, which does not hold
```

So an address is read in one situation only: it came with a message, from Windows, and the
message's number says what is there. Each kind of message that carries one has a reader of its
own (`winuser.Create` for the message a window gets when it is made, `richedit.MsgFilter` for a
key or a click in an edit control), and each asks the fact and its own number.
[TinyRetroPad](https://github.com/hamzamez/tinyretropad), a text editor written in this language, uses two of them, and
[its tutorial](https://hamzamez.github.io/tinyretropad/) reads that editor whole, as twelve lessons on programming Windows.

It is a fact believed, as [chapter 24](targets.md)'s declarations are, and it is honest to say what it rests
on: Windows delivers what its documentation says. What it removes is the program's own part in
the mistake.

### What a window remembers

A real window remembers more than a count: the controls it made, which are not there until it makes
them, and the name of the file it shows. Both go in the record:

<!-- file docs/book/code/c/no-remember.oro -->
```oro
use win/print
use windows/winuser
use windows/windef
use windows/minwindef

set S = record { child ∈ Option(windef.HWND), name ∈ Array(0..255) }

fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case {
        m == 32768 -> {
            old = s.name
            s.name := array { 74, 0 }
            s.child := 'some(h)
            ignore(print.print_int(old[0]))
            0
        }
        m == 32769 -> {
            ignore(print.print_int(case s.child { 'some(c) -> if c == h { 1 } else { 2 }; 'none -> 0 }))
            t = s.name
            ignore(print.print_int(t[0]))
            0
        }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}

export fn main() {
    var s := record { child : 'none, name : array { 79, 0, 0, 0 } }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroRemember" }
    ignore(winuser.RegisterClassA(wc))
    case winuser.CreateWindowExA(0, "OroRemember", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
            ignore(winuser.SendMessageA(h, 32768, 0, 0))
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
        }
        'none -> ignore(print.print_str("no window"))
    }
}
```

<!-- build windows docs/book/code/c/no-remember.oro -->
```
oro: main, line 31: the `windows/winuser`.WNDPROC at its field: oro-main~1~cb, line 12: a callback's state keeps name's table at its length, 4 (ADR 0199), and is given one of another
```

`child` is an `Option` of a handle, `'none` until there is one. `name` is a table, and since the state
is memory the program has for its whole run, its length is the one it is given at the start: four, here.
A name of two entries is not one of four, and the write is refused. With a name of four:

<!-- file docs/book/code/c/remember.oro -->
```oro
use win/print
use windows/winuser
use windows/windef
use windows/minwindef

set S = record { child ∈ Option(windef.HWND), name ∈ Array(0..255) }

fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case {
        m == 32768 -> {
            old = s.name
            s.name := array { 74, 0, 0, 0 }
            s.child := 'some(h)
            ignore(print.print_int(old[0]))
            0
        }
        m == 32769 -> {
            ignore(print.print_int(case s.child { 'some(c) -> if c == h { 1 } else { 2 }; 'none -> 0 }))
            t = s.name
            ignore(print.print_int(t[0]))
            0
        }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}

export fn main() {
    var s := record { child : 'none, name : array { 79, 0, 0, 0 } }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroRemember" }
    ignore(winuser.RegisterClassA(wc))
    case winuser.CreateWindowExA(0, "OroRemember", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
            ignore(winuser.SendMessageA(h, 32768, 0, 0))
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
        }
        'none -> ignore(print.print_str("no window"))
    }
}
```

<!-- run windows docs/book/code/c/remember.oro -->
```
0
79
79
1
74
```

The first message finds no child and the name's first letter, 79 (`O`). The second reads the name into
`old`, writes another over it, and prints `old[0]`, which is still 79: a table is a value, so reading one
out of the state takes a copy, and what is written later is written to the state. The third finds the
child and 74 (`J`). `s.name := …` writes the name and nothing else of `s`.

---

### A struct Windows keeps

Most calls give back what they are lent. `GetOpenFileNameA` reads your struct, writes it, and returns, and then the struct is
yours again. The Find dialog is not like that. `FindTextA` shows the dialog and returns *at once*, with the dialog still open; it
has kept the address of your struct, and each time the user presses Find Next, Windows writes what they typed into the struct's
buffer and sends your window a message. It stops when the dialog closes, which may be an hour later.

In C this is a bug waiting: put the struct in a local variable of the function that opens the dialog, and the function returns, and
Windows goes on writing into memory that is now something else's. Every Windows programmer has made the mistake once.

The declaration says what the function does with it, `where fr ↦ _`. That is the fourth row of [§26.7](memory.md#reading)'s table: the call takes the
struct, and nothing in the header gives it back:

<!-- part targets/win32/commdlg.oro -->
```oro
    pub fn FindTextA(fr ∈ FINDREPLACEA inout) (r ∈ Option(windef.HWND)) where fr ↦ _ { host expr call FindTextA stdcall lib "comdlg32" niche NULL }
```

and the compiler asks of the struct what Windows needs of it, that it last as long as the program:

<!-- file docs/book/code/c/no-kept.oro -->
```oro
use windows/commdlg

fn ask() {
    var fr := record { hwndOwner : 'none, Flags : 1, lpstrFindWhat : alloc(array { 0 : k ∈ 0..127 }),
        lpstrReplaceWith : alloc(array { 0 : k ∈ 0..127 }) }
    ignore(commdlg.FindTextA(fr))
}

export fn main() { ask() }
```

<!-- build windows docs/book/code/c/no-kept.oro -->
```
oro: ask, line 6: a host keeps the address of the struct it is given here, and the `var` is of a scope that runs more than once, or is not the entry point's: it takes a `var` of the entry point's own block, one for the whole run (ADR 0191)
```

It must be a `var` of `main`'s own block, as a window procedure's state is. Here is the dialog, opened, typed into, and closed by
the program itself, which stands in for the user:

<!-- file docs/book/code/c/kept-find.oro -->
```oro
use win/print
use windows/winuser
use windows/windef
use windows/minwindef
use windows/commdlg

set S = record { find ∈ minwindef.UINT, seen ∈ 0..1000, sum ∈ 0..100000 }

// the bytes of a C string in t, added up
fn weight(t ∈ Array(0..255)) (0..32640) where len(t) == 128 {
    loop i = 0, n = 0 { i >= len(t) -> n; t[i] == 0 -> n; else -> again(i + 1, n + t[i]) }
}

fn step(s ∈ S inout, fr ∈ commdlg.FINDREPLACEA inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    find = s.find
    if m == find && find != 0 {
        flags = fr.Flags
        if flags & 64 != 0 {
            winuser.PostQuitMessage(7)
            0
        } else {
            n = s.seen
            t = fr.lpstrFindWhat
            s.sum := weight(t)
            s.seen := if n < 1000 { n + 1 } else { n }
            0
        }
    } else {
        winuser.DefWindowProcA(h, m, w, l)
    }
}

export fn main() {
    var s := record { find : 0, seen : 0, sum : 0 }
    var fr := record { hwndOwner : 'none, Flags : 1, lpstrFindWhat : alloc(array { 0 : k ∈ 0..127 }),
        lpstrReplaceWith : alloc(array { 0 : k ∈ 0..127 }) }
    s.find := winuser.RegisterWindowMessageA("commdlg_FindReplace")
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, fr, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroFind" }
    a = winuser.RegisterClassA(wc)
    case winuser.CreateWindowExA(0, "OroFind", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            fr.hwndOwner := 'some(h)
            case commdlg.FindTextA(fr) {
                'some(d) -> {
                    ignore(winuser.SetDlgItemTextA(d, 1152, "needle"))
                    ignore(winuser.PostCommand(d, 1))
                    ignore(winuser.PostCommand(d, 2))
                    loop n = 0, quit = 0 - 1 {
                        quit >= 0 -> {
                            ignore(print.print_int(quit))
                            ignore(print.print_int(s.seen))
                            ignore(print.print_int(s.sum))
                            ignore(print.print_int(fr.Flags & 64))
                        }
                        n > 100000 -> ()
                        else -> {
                            (msg, r) = winuser.GetMessageA('none, 0, 0)
                            x = winuser.IsDialogMessageA(d, msg)
                            if x == 0 {
                                ignore(winuser.TranslateMessage(msg))
                                ignore(winuser.DispatchMessageA(msg))
                            } else { () }
                            again(n + 1, if r > 0 { 0 - 1 } else { if msg.wParam < 1000 { msg.wParam } else { 1000 } })
                        }
                    }
                }
                'none -> { ignore(print.print_int(commdlg.CommDlgExtendedError())); () }
            }
        }
        'none -> ignore(print.print_str("no window"))
    }
}
```

<!-- run windows docs/book/code/c/kept-find.oro -->
```
7
1
621
64
```

`fr` is written by three hands: `main`, the window procedure, and Windows. It is one piece of memory, laid out as the header lays it
out, and everyone reads what was written last. Three things follow.

- **`t = fr.lpstrFindWhat` is a copy.** A table does not change, and the dialog will write that buffer again at the next message. So
  reading the field takes its 128 bytes as they are now.
- **`fr.hwndOwner := 'some(h)` writes one field** and leaves the others, which may be Windows' by then.
- **A buffer's length is fixed where `fr` is made.** It is `main`'s memory for the whole run, so it is a number in the program.

`step` may be lent `fr` and may open the dialog itself, as a menu command does: a function that hands its `inout` parameter to
`FindTextA` keeps it too, and what it is given is asked the same.

## 27.8 A function Windows calls during one call

`EnumWindows` passes each top-level window, in turn, to a function, and stops at the first that
answers 0; then it answers 0 itself. So for a function p that only computes, its answer is "p holds
for every window", ∀h ∈ W. p(h), and ∀ distributes over "and":
∀h. (p(h) ∧ q(h)) = (∀h. p(h)) ∧ (∀h. q(h)). This program checks it for every pair of constant
predicates, a and b each 0 or 1, printing 10 × the left side + the right side:

<!-- file docs/book/code/c/allwindows.oro -->
```oro
use win/print
use windows/winuser

export fn main() {
    loop i = 0 {
        i < 4 -> {
            a = i % 2
            b = i / 2
            both = winuser.EnumWindows(fn(h) { if a == 1 && b == 1 { 1 } else { 0 } })
            pa = winuser.EnumWindows(fn(h) { a })
            pb = winuser.EnumWindows(fn(h) { b })
            lhs = if both != 0 { 1 } else { 0 }
            rhs = if pa != 0 && pb != 0 { 1 } else { 0 }
            print.print_int(10 * lhs + rhs)
            again(i + 1)
        }
        else -> print.print_int(i)
    }
}
```

<!-- run windows docs/book/code/c/allwindows.oro -->
```
0
0
0
11
4
```

<!-- run windows32 docs/book/code/c/allwindows.oro -->
```
0
0
0
11
4
```

It needs one window to exist, which a desktop has: over no windows at all, ∀ is 1 for every p.

The `fn` is [chapter 24](targets.md)'s callback during the call, with one more step, because a C function is
code alone, with nowhere to keep `a` and `b`. Its declaration says where Windows hands back a word
of the caller's choosing:

```oro
pub set WNDENUMPROC = fn(h ∈ windef.HWND) (r ∈ minwindef.BOOL) ordered
repr WNDENUMPROC c(h, ctx) stdcall
pub fn EnumWindows(f ∈ WNDENUMPROC) (r ∈ minwindef.BOOL) { host expr call EnumWindows(f, ctx(f)) stdcall lib "user32" }
```

`ctx` is that word, `LPARAM`: the compiler puts `a` and `b` in a record in `main`'s frame, passes
its address as `ctx(f)`, and the function it makes for the `fn` reads them back from there. A
program never writes `ctx`; it writes `EnumWindows(fn(h) { … })`.

`ordered` is [chapter 24](targets.md)'s promise ([§24.6](targets.md#a-function-the-host-calls)). Windows documents that it passes "the handle to each window, in turn":
one call after another, and what it passes is its answer, a list given one element at a time. So the
`fn` may do what a loop's body over that list may: count, keep what it meets, stop. What Windows
does not promise is how many windows there are, or in which order they come. A program that keeps
them in a table with no guard is refused:

<!-- file docs/book/code/c/no-visitor.oro -->
```oro
use win/print
use windows/winuser

export fn main() {
    var kept := array { 0 : _ ∈ 0..2 }
    var k := 0
    ignore(winuser.EnumWindows(fn(h) {
        kept[k] := winuser.IsWindowVisible(h)
        k := k + 1
        1
    }))
    print.print_int(k)
}
```

<!-- build windows docs/book/code/c/no-visitor.oro -->
```
oro: main, line 8: kept[k] := … is a store, defined only on its table's domain, and k < len(kept) does not follow
```

The index may pass the table's end: the fourth window would. It cannot be negative, and that is
*known*: `k` starts at 0 and every write raises it, so whatever the number of calls it is a natural
number. With a guard it is inside the table. This program keeps whether each of the first three windows is visible,
and stops there:

<!-- file docs/book/code/c/visitor.oro -->
```oro
use win/print
use windows/winuser

export fn main() {
    var kept := array { 0 : _ ∈ 0..2 }
    var k := 0
    var met := 0
    r = winuser.EnumWindows(fn(h) {
        v = if winuser.IsWindowVisible(h) != 0 { 1 } else { 0 }
        if k < 3 && met < 3 {
            kept[k] := v
            k := k + 1
            met := met + v
        }
        if k < 3 { 1 } else { 0 }
    })
    print.print_int(if (r == 0) == (k == 3) { 1 } else { 0 })
    print.print_int(kept[0] + kept[1] + kept[2] - met)
}
```

<!-- run windows docs/book/code/c/visitor.oro -->
```
1
0
```

<!-- run windows32 docs/book/code/c/visitor.oro -->
```
1
0
```

The first line says that `EnumWindows` answered 0 exactly when the `fn` stopped it, as its page
promises. The second is the difference between the three flags kept and the visible windows counted.
Which windows they were is Windows' to say, so the program prints nothing that depends on it.

---

## 27.9 Text from Windows

[§27.3](#a-string-for-c) sent a string to C. The other way, Windows fills a buffer with a C string and says
how long it is. `GetWindowTextA` copies a window's text into a buffer, and its page says the count
it returns is "the length, in characters, of the copied string, not including the terminating null
character". A C string's length is the position of its first 0, so that sentence is a claim about
the buffer, and the declaration states it as [chapter 19](proofs.md)'s `∀`:

<!-- part targets/win32/winuser.oro -->
```oro
    pub fn GetWindowTextA(w ∈ windef.HWND, b ∈ Array(0..255) inout) (r ∈ minwindef.INT)
        where len(b) >= 1 && len(b) <= 2^31-1
        ensure 0 <= r && r <= len(b) - 1 && (∀ i ∈ 0..r-1 : b'[i] != 0) && (r > 0 ⇒ b'[r] == 0)
    {
        host expr call GetWindowTextA(w, b, len(b)) stdcall lib "user32"
    }
```

In the `ensure`, `b'` is the buffer after the call, the text Windows wrote, and a bare `b` would
be the buffer as it was given ([§24.5](targets.md#a-declaration-is-believed)). A length is the same either way, so `len(b)` needs no
mark. When the call fails, r is 0 and the page says nothing of the buffer, so its 0 is promised
only for r > 0.

No compiler can check what Windows does. So this `ensure` is believed, as a host function's purity
is, and the sentence it rests on is kept beside it: `gauntlet/stdlib/host-ensures-evidence.txt`
gives each part of every such promise its page and sentence, and a test fails when a promise has no
sentence, or a sentence no promise.

What the promise buys. Here is C's `strnlen`, the position of the first 0, written in the
language, with the claim that it is r when the first r bytes hold no 0 and the next one is 0. A
table that is not such a string is refused at the call, its last byte 33 and not 0:

<!-- file docs/book/code/c/no-cstr.oro -->
```oro
use win/print

fn cstrlen(b ∈ Array(0..255), r ∈ Int) (n ∈ Int)
    where 0 <= r && r < len(b) && (∀ i ∈ 0..r-1 : b[i] != 0) && b[r] == 0
    ensure n == r
{
    loop i = 0 invariant 0 <= i && i <= r {
        b[i] != 0 -> again(i + 1)
        else -> i
    }
}

export fn main() {
    print.print_int(cstrlen(array { 72, 105, 33 }, 2))
}
```

<!-- build windows docs/book/code/c/no-cstr.oro -->
```
oro: main, line 14: cstrlen's `where` is false at a call: cstrlen requires b(r) == 0, which is false, with b = array { 72, 105, 33 }, r = 2
```

A window's text is such a string, by Windows' promise:

<!-- file docs/book/code/c/windowtext.oro -->
```oro
use windows/winuser
use windows/windef
use windows/fileapi
use windows/processenv
use win/print

fn cstrlen(b ∈ Array(0..255), r ∈ Int) (n ∈ Int)
    where 0 <= r && r < len(b) && (∀ i ∈ 0..r-1 : b[i] != 0) && b[r] == 0
    ensure n == r
{
    loop i = 0 invariant 0 <= i && i <= r {
        b[i] != 0 -> again(i + 1)
        else -> i
    }
}

// the window's text: read inside the buffer's scope, whose value is its frozen
// table and the count, the host's promise carried to both
fn show(w ∈ windef.HWND) {
    (b, r) = {
        var t := array { 0 : _ ∈ 0..63 }
        n = winuser.GetWindowTextA(w, t)
        (t, n)
    }
    case {
        r > 0 -> {
            print.print_int(r)
            print.print_int(cstrlen(b, r))
            expect 'some(out) = processenv.GetStdHandle(4294967285) else "no output"
            (put, ok) = fileapi.WriteFile(out, b[0:r])
            ignore(put)
            ignore(ok)
        }
        else -> ignore(print.print_int(0))
    }
    ignore(winuser.DestroyWindow(w))
}

// a window, or none: CreateWindowExA's failure is NULL, its result's niche
// and the parent, menu and instance are none, each its NULL
export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "TinyRetroPad", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            ignore(print.print_int(1))
            show(w)
        }
        'none -> ignore(print.print_int(0))
    }
}
```

<!-- run windows docs/book/code/c/windowtext.oro -->
```
1
12
12
TinyRetroPad
```

The window is never shown: its style is `WS_POPUP`, 2^31, without `WS_VISIBLE`, and its parent, menu and instance are `'none`. Both counts are 12, and they were known to be equal
before the program ran: the call to `cstrlen` owes its `where`, and the promise gives it. Its own
`ensure` is proven by the loop: a step from `b[i] != 0` keeps `i <= r`, because `b[r]` is 0 and
`b[i]` is not, so i is not r; and the loop ends at i = r, the first position the promise does not
cover. Then the bytes are written as Windows wrote them, `b[0:r]`.

The promise is used after the block where the buffer lives: what a block knows about the values it
hands out crosses it, so `b[0:r]` is proven inside `b` with no test. Nor does `cstrlen` test that `i` is
inside the buffer, as C's careful `strnlen` does: the invariant says `i <= r`, the `where` says
`r < len(b)`, and that is the proof. It is the loop C's `strlen` runs, the one that reads on into other
memory when the 0 is missing, with the 0 proven to be there.

TinyRetroPad's save and load (`pieces/save.oro` in the translation's own repository) is this: a window's text written to a file
with `CreateFileA` and `WriteFile`, read back with `ReadFile`, and removed, each handle a type of
its own and each failure a `case`.

**And back to Windows.** The text can go back to Windows as it came, as the name of a file, without
becoming a `String` on the way. What C reads at a `const char *` is the bytes before the first 0, so
a table holding a 0 already is a C string, at the same address a string's bytes would be. A C-string
parameter takes either: a `String` with no 0 in it ([§27.3](#a-string-for-c)), or a table with one, its first 0 ending
the string and the bytes after it ignored. What the table owes is that it holds a 0,
`∃ i ∈ 0..len(b) - 1 : b[i] == 0`, the `∃` of [chapter 19](proofs.md). Here the window's text names a file to
create and then remove, and nothing tests the count:

<!-- file docs/book/code/c/no-cbuf.oro -->
```oro
use windows/winuser
use windows/windef
use windows/fileapi
use windows/handleapi
use win/print

fn bit(c ∈ Bool) { if c { 1 } else { 0 } }

fn touch(w ∈ windef.HWND) {
    (b, r) = {
        var t := array { 0 : _ ∈ 0..63 }
        n = winuser.GetWindowTextA(w, t)
        (t, n)
    }
    ignore(print.print_int(r))
    case {
        r >= 0 -> {
            made = case fileapi.CreateFileA(b, 2^30, 0, 'none, 2, 128, 'none) {
                'some(h) -> {
                    ignore(handleapi.CloseHandle(h))
                    1
                }
                'none -> 0
            }
            ignore(print.print_int(made))
            ignore(print.print_int(bit(fileapi.DeleteFileA(b) != 0)))
        }
        else -> ignore(print.print_int(-1))
    }
}

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "trp-name.txt", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            touch(w)
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
```

<!-- build windows docs/book/code/c/no-cbuf.oro -->
```
oro: touch, line 18: `windows/fileapi`.CreateFileA requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0, which does not follow here
```

The promise is `r > 0 ⇒ b[r] == 0`, and with `r >= 0` the count may be 0, where it says nothing. With
`r > 0` the 0 is at `b[r]`, and that index is the witness the `∃` asks for:

<!-- file docs/book/code/c/cbuf.oro -->
```oro
use windows/winuser
use windows/windef
use windows/fileapi
use windows/handleapi
use win/print

fn bit(c ∈ Bool) { if c { 1 } else { 0 } }

fn touch(w ∈ windef.HWND) {
    (b, r) = {
        var t := array { 0 : _ ∈ 0..63 }
        n = winuser.GetWindowTextA(w, t)
        (t, n)
    }
    ignore(print.print_int(r))
    case {
        r > 0 -> {
            made = case fileapi.CreateFileA(b, 2^30, 0, 'none, 2, 128, 'none) {
                'some(h) -> {
                    ignore(handleapi.CloseHandle(h))
                    1
                }
                'none -> 0
            }
            ignore(print.print_int(made))
            ignore(print.print_int(bit(fileapi.DeleteFileA(b) != 0)))
        }
        else -> ignore(print.print_int(-1))
    }
}

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "trp-name.txt", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            touch(w)
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
```

<!-- run windows docs/book/code/c/cbuf.oro -->
```
12
1
1
```

The window's 12 bytes name the file; `CreateFileA` creates it and `DeleteFileA` removes it, each
given the table itself. Nothing was copied and nothing was decoded: the bytes went from Windows to
Windows. TinyRetroPad's LoadStartupFile does the same with the path its Open dialog wrote
(its `file.oro`). There the 0 is `GetOpenFileNameA`'s promise on OK, from the page's
sentence that the buffer must hold the path "including the terminating NULL character", since a
buffer too small is a failure. The text it reads goes into a table one byte longer than the file,
the program stores the 0 after what `ReadFile` wrote, and `SetWindowTextA` takes that table too.

A call with a part of a buffer, `t[8:40]` ([§27.1](#writing-to-the-console-the-way-c-does)), gets the promise about that part: its 0 at
`t[8 + n]`, which is proven, and not at `t[n]`, which is refused (`examples/logic/segment.oro`).

### Text that Windows lends: the clipboard

Everything so far filled a buffer of the program's. The clipboard works the other way. Windows
holds the text in a block of its own memory, and a program that wants it must ask for the block
to be *locked*, read it, and *unlock* it. Between the two calls the block stays where it is.
After the unlock, Windows may move it or free it, and the address the program was given points
at whatever is there next.

That is a pair of calls with a rule between them, and C states the rule in prose. Here it is in
the two declarations, with [chapter 26](memory.md)'s symbol:

<!-- part targets/win32/winbase.oro -->
```oro
    pub fn GlobalLock(h ∈ minwindef.HGLOBAL) (p ∈ Option(Locked)) ensure p ↦ _ { host expr call GlobalLock stdcall lib "kernel32" niche NULL }
    pub fn GlobalUnlock(h ∈ minwindef.HGLOBAL, p ∈ Locked) (r ∈ minwindef.BOOL) where p ↦ _ { host expr call GlobalUnlock(h) stdcall lib "kernel32" }
```

`GlobalLock` *gives*: `ensure p ↦ _`, the memory at p is yours. `GlobalUnlock` *takes*: the same
claim in its `where`, which is the side a caller must supply, so the call uses it up. (C's
`GlobalUnlock` is given the block alone. Here it is given the address too, so that the program
says which lock it is ending.) Three mistakes follow from those two lines, and each is refused.

Reading after the unlock:

<!-- file docs/book/code/c/no-unlocked.oro -->
```oro
use windows/minwindef
use windows/winbase
use windows/winuser

// how long is the text a block holds?
fn length(h ∈ minwindef.HGLOBAL) (Int) {
    case winbase.GlobalLock(h) {
        'some(p) -> {
            ignore(winbase.GlobalUnlock(h, p))
            winbase.LockedLength(p)
        }
        'none -> 0 - 1
    }
}

export fn main() (Int) {
    case winuser.GetClipboardData(1) { 'some(h) -> length(h); 'none -> 0 - 1 }
}
```

<!-- build windows docs/book/code/c/no-unlocked.oro -->
```
oro: main: what `windows/winbase`.GlobalLock gives is read after `windows/winbase`.GlobalUnlock, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)
```

Forgetting the unlock on one path, here the one where the text is long:

<!-- file docs/book/code/c/no-locked.oro -->
```oro
use windows/minwindef
use windows/winbase
use windows/winuser

// how long is the text a block holds?
fn length(h ∈ minwindef.HGLOBAL) (Int) {
    case winbase.GlobalLock(h) {
        'some(p) -> {
            n = winbase.LockedLength(p)
            if n > 100 { 0 - 1 } else {
                ignore(winbase.GlobalUnlock(h, p))
                n
            }
        }
        'none -> 0 - 1
    }
}

export fn main() (Int) {
    case winuser.GetClipboardData(1) { 'some(h) -> length(h); 'none -> 0 - 1 }
}
```

<!-- build windows docs/book/code/c/no-locked.oro -->
```
oro: main: what `windows/winbase`.GlobalLock gives is not given up on every path: `windows/winbase`.GlobalUnlock takes it, `where p ↦ _` (ADR 0261)
```

And unlocking twice, which gives a second, later lock's memory away under someone else:

<!-- file docs/book/code/c/no-twice.oro -->
```oro
use windows/minwindef
use windows/winbase
use windows/winuser

// how long is the text a block holds?
fn length(h ∈ minwindef.HGLOBAL) (Int) {
    case winbase.GlobalLock(h) {
        'some(p) -> {
            n = winbase.LockedLength(p)
            ignore(winbase.GlobalUnlock(h, p))
            ignore(winbase.GlobalUnlock(h, p))
            n
        }
        'none -> 0 - 1
    }
}

export fn main() (Int) {
    case winuser.GetClipboardData(1) { 'some(h) -> length(h); 'none -> 0 - 1 }
}
```

<!-- build windows docs/book/code/c/no-twice.oro -->
```
oro: main: what `windows/winbase`.GlobalLock gives is given up again, by `windows/winbase`.GlobalUnlock, after `windows/winbase`.GlobalUnlock, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)
```

Each of the three compiles in C, and each is a real kind of fault: a use after free, a leak that
keeps a block pinned, and a double release. The working order is the only one left: lock, read,
unlock, once, on every path. `examples/clip/paste.oro` is a whole program in that order. It
prints the clipboard's text, copying it into a buffer of its own between the lock and the unlock:

<!-- part examples/clip/paste.oro -->
```oro
                var b := array { 0 : k ∈ 0..n }          // its bytes, and the NUL lstrcpynA writes
                ignore(winbase.LockedText(b, p, n + 1))
                ignore(winbase.GlobalUnlock(h, p))
                case processenv.GetStdHandle(4294967285) {   // STD_OUTPUT_HANDLE
                    'some(out) -> { (put, ok) = fileapi.WriteFile(out, b[0:n]); if ok != 0 && put == n { 0 } else { 1 } }
                    'none -> 1
                }
```

After the third line, `p` is gone and `b` is the program's, so the write that follows reads `b`.
(The book's check builds these programs and does not run them: a program that reads the
clipboard would read yours.)

### What a program owes when it ends

"Once, on every path" has one path that is easy to forget: the one that leaves `main`. Windows
lends a *device context*, the thing a program draws on, by `GetDC`, and takes it back by
`ReleaseDC`. They are declared as the lock and the unlock are, `ensure r ↦ _` on the one and
`where d ↦ _` on the other. This program asks the screen's whether it has colours at all, and
ends:

<!-- file docs/book/code/c/no-dc.oro -->
```oro
use win/print
use windows/winuser
use windows/wingdi

export fn main() {
    case winuser.GetDC('none) {                    // the screen's device context
        'some(d) -> ignore(print.print_int(if wingdi.GetDeviceCaps(d, 12) > 0 { 1 } else { 0 }))   // BITSPIXEL
        'none -> ()
    }
}
```

<!-- build windows docs/book/code/c/no-dc.oro -->
```
oro: main: what `windows/winuser`.GetDC gives is not given up on every path: `windows/winuser`.ReleaseDC takes it, `where p ↦ _` (ADR 0261)
```

Nothing would have gone wrong. When a process ends Windows takes back everything it lent, and
C programmers leave such things unreleased at the end of `main` every day. The refusal is there
because of what happens next to such a program: `main` becomes a function that something else
calls, in a loop, and the leak that did not matter is now one device context a round. A
program's end is held to what any return is held to, so that nothing changes on that day.

<!-- file docs/book/code/c/dc.oro -->
```oro
use win/print
use windows/winuser
use windows/wingdi

export fn main() {
    case winuser.GetDC('none) {                    // the screen's device context
        'some(d) -> {
            print.print_int(if wingdi.GetDeviceCaps(d, 12) > 0 { 1 } else { 0 })   // BITSPIXEL
            ignore(winuser.ReleaseDC('none, d))
        }
        'none -> ()
    }
}
```

<!-- run windows docs/book/code/c/dc.oro -->
```
1
```

A program that *stops* is another matter. `abandon`, a trap, an exit with a status that is not
0: none of these is an end the program chose in good order, and nothing is owed on them. This
is accepted, with no `ReleaseDC` on the path that gives up:

<!-- file docs/book/code/c/dc-stop.oro -->
```oro
use win/print
use windows/winuser
use windows/wingdi

export fn main() {
    case winuser.GetDC('none) {
        'some(d) -> {
            if wingdi.GetDeviceCaps(d, 12) < 8 { abandon("too few colours") }
            ignore(winuser.ReleaseDC('none, d))
            ignore(print.print_int(1))
        }
        'none -> ()
    }
}
```

<!-- run windows docs/book/code/c/dc-stop.oro -->
```
1
```

### A handle that has to be closed

A handle is a number. Behind it is a row of a table that Windows keeps for each process, which says
what the number names and what the program may do with it. `CloseHandle` gives the row back. A
program that forgets keeps the row until it ends, and the programs that matter are the ones that do
not end: a service, a server, an editor left open for a month, each forgetting one handle more every
time round. Task Manager has a column for it, *Handles*, and a number there that only climbs is one
of the oldest diagnoses in Windows programming. In 2009 Mark Russinovich measured where the climb
stops: one process may hold a little under seventeen million handles, and after that every call that
opens anything fails.

`CloseHandle` is declared as `ReleaseDC` was, `where h ↦ _`: it takes what a call gave. So the call
that answers a handle has to say that it gives one. `CreateFileA` does, in [§27.4](#a-handle-is-a-type-of-its-own), `ensure r ↦ _`, and
its `'none` gave nothing and owes nothing. `GetStdHandle` says no such thing, so the console's handle
cannot be closed, which is right: the console was there before the program, and is not the
program's to close.

<!-- file docs/book/code/c/no-close-console.oro -->
```oro
use win/print
use windows/handleapi
use windows/processenv

export fn main() {
    case processenv.GetStdHandle(4294967285) {
        'some(out) -> print.print_int(handleapi.CloseHandle(out))
        'none -> print.print_int(0)
    }
}
```

<!-- build windows docs/book/code/c/no-close-console.oro -->
```
oro: main: `windows/handleapi`.CloseHandle takes h, `where h ↦ _`, and it is what the host's GetStdHandle answers, which does not say it gives it: only what a call gave the function, `ensure r ↦ _`, is its to give up (ADR 0261)
```

Many functions do not answer the handle. They answer a `BOOL`, whether they succeeded, and write the
handle where the program points, which here is a second answer. `OpenProcessToken` opens the
process's *token*, Windows' record of who the program runs as:

<!-- part targets/win32/processthreadsapi.oro -->
```oro
    pub fn OpenProcessToken(ProcessHandle ∈ winnt.HANDLE, DesiredAccess ∈ minwindef.DWORD) (TokenHandle ∈ Option(winnt.HANDLE), r ∈ minwindef.BOOL) ensure ProcessHandle' ↦ _ && (r != 0 ⇒ TokenHandle ↦ _) { host expr call OpenProcessToken(ProcessHandle, DesiredAccess, &TokenHandle) stdcall lib "advapi32" }
```

`r != 0 ⇒ TokenHandle ↦ _` is read as it is written: where the answer is not 0, the handle was
given. A program that asks, and forgets:

<!-- file docs/book/code/c/no-token.oro -->
```oro
use win/print
use windows/processthreadsapi

export fn main() {
    (t, r) = processthreadsapi.OpenProcessToken(processthreadsapi.GetCurrentProcess(), 8)   // TOKEN_QUERY
    print.print_str(if r == 0 { "no token" } else { "a token" })
}
```

<!-- build windows docs/book/code/c/no-token.oro -->
```
oro: main: what `windows/processthreadsapi`.OpenProcessToken gives is not given up on every path: `windows/handleapi`.CloseHandle takes it, `where p ↦ _` (ADR 0261)
```

Only one of the two arms had anything to forget, and the refusal is for that one. The arm where
`r == 0` owes nothing, and the other closes what it was given:

<!-- file docs/book/code/c/token.oro -->
```oro
use win/print
use windows/handleapi
use windows/processthreadsapi

export fn main() {
    (t, r) = processthreadsapi.OpenProcessToken(processthreadsapi.GetCurrentProcess(), 8)   // TOKEN_QUERY
    if r == 0 { print.print_str("no token") } else {
        case t {
            'some(h) -> {
                ignore(handleapi.CloseHandle(h))
                print.print_str("a token, closed")
            }
            'none -> print.print_str("nothing")
        }
    }
}
```

<!-- run windows docs/book/code/c/token.oro -->
```
a token, closed
```

A careful programmer may want to close it in both arms, to be safe. That is refused too:

<!-- file docs/book/code/c/no-both-arms.oro -->
```oro
use win/print
use windows/handleapi
use windows/processthreadsapi

export fn main() {
    (t, r) = processthreadsapi.OpenProcessToken(processthreadsapi.GetCurrentProcess(), 8)   // TOKEN_QUERY
    if r == 0 {
        case t { 'some(h) -> ignore(handleapi.CloseHandle(h)); 'none -> () }
        print.print_str("no token")
    } else {
        case t { 'some(h) -> ignore(handleapi.CloseHandle(h)); 'none -> () }
        print.print_str("a token, closed")
    }
}
```

<!-- build windows docs/book/code/c/no-both-arms.oro -->
```
oro: main: `windows/handleapi`.CloseHandle takes what `windows/processthreadsapi`.OpenProcessToken gives where that call says it did not succeed, and gave nothing: give it up where it did (ADR 0306)
```

Where the call failed, Windows wrote nothing, and what stands in the handle's place is whatever was
there before. Closing it is not safe at all. Windows uses a closed handle's number again for the
next thing opened, so a number closed without being owned may be another part of the program's open
file.

### What another function ends

Windows' page for `FindFirstFile`, which begins a search through a folder, has a sentence that many
programmers have read after the fact: the search's handle is closed "by using the FindClose
function, not CloseHandle". In C both take a `HANDLE`, the compiler accepts either, and the wrong
one is found, if it is found, while the program runs. A search is not alone in this. A heap is ended
by `HeapDestroy`, an event log by `CloseEventLog`, a watch on a folder by
`FindCloseChangeNotification`, and the declarations here count 114 such kinds.

[§27.4](#a-handle-is-a-type-of-its-own) said that a handle is a type of its own, so that a window is no device context. The same
answers this. What another function than `CloseHandle` ends is a set of its own, and no `HANDLE`:

<!-- part targets/win32/heapapi.oro -->
```oro
    pub fn HeapCreate(flOptions ∈ minwindef.DWORD, dwInitialSize ∈ basetsd.SIZE_T, dwMaximumSize ∈ basetsd.SIZE_T) (r ∈ Option(HEAP)) ensure r ↦ _ { host expr call HeapCreate stdcall lib "kernel32" niche NULL }
    pub fn HeapDestroy(hHeap ∈ HEAP) (r ∈ minwindef.BOOL) where hHeap ↦ _ { host expr call HeapDestroy stdcall lib "kernel32" }
```

A *heap* is a pool of memory that a program asks Windows for and takes pieces from. `HeapCreate`
answers a `HEAP`, and gives it; `HeapDestroy` takes one. Close it as if it were a file:

<!-- file docs/book/code/c/no-heap.oro -->
```oro
use win/print
use windows/handleapi
use windows/heapapi

export fn main() {
    case heapapi.HeapCreate(0, 4096, 0) {
        'some(heap) -> print.print_int(handleapi.CloseHandle(heap))
        'none -> print.print_int(0)
    }
}
```

<!-- build windows docs/book/code/c/no-heap.oro -->
```
oro: main, line 7: in argument 1 of `win/print`.print_int: in argument 1 of `windows/handleapi`.CloseHandle: a value is `windows/heapapi`.HEAP, but `windows/winnt`.HANDLE is required here
```

It is [§27.4](#a-handle-is-a-type-of-its-own)'s refusal, word for word, and nothing was added to the language for it. With the heap's
own end, the program runs:

<!-- file docs/book/code/c/heap.oro -->
```oro
use win/print
use windows/heapapi

export fn main() {
    case heapapi.HeapCreate(0, 4096, 0) {
        'some(heap) -> print.print_int(heapapi.HeapDestroy(heap))
        'none -> print.print_int(0)
    }
}
```

<!-- run windows docs/book/code/c/heap.oro -->
```
1
```

Forgetting `HeapDestroy` is refused as forgetting `CloseHandle` was. And every process has a heap
that Windows made before `main` began, which `GetProcessHeap` answers. Its declaration says nothing
of giving it, so the program cannot destroy the heap it stands on:

<!-- file docs/book/code/c/no-own-heap.oro -->
```oro
use win/print
use windows/heapapi

export fn main() {
    print.print_int(heapapi.HeapDestroy(heapapi.GetProcessHeap()))
}
```

<!-- build windows docs/book/code/c/no-own-heap.oro -->
```
oro: main: `windows/heapapi`.HeapDestroy takes hHeap, `where hHeap ↦ _`, and it is what `windows/heapapi`.GetProcessHeap answers, which does not say it gives it: only what a call gave the function, `ensure r ↦ _`, is its to give up (ADR 0261)
```

### Windows' other text: UTF-16

Every function so far ended in `A`. Windows has two of most functions that take text. The `A`
ones take text of eight bits a unit, and the `W` ones text of sixteen, UTF-16, which is what
Windows itself has been made of since Windows NT in 1993. Unicode was then a code of sixteen
bits, 65,536 characters and no more, and "wide" was going to be enough for every language at
one unit a letter. Three years later it was not, and a pair of units was invented for what did
not fit. The name stayed. About a thousand functions have a `W` and no `A` at all.

A `W` function takes no new kind of value. **A text in UTF-16 is the table of its bytes**:
two for each unit, the lower first, and a unit of zero at the end. What the function owes is
written in its `where`, and a table that does not end in that zero is refused:

<!-- file docs/book/code/c/no-wide.oro -->
```oro
use win/print
use windows/shlwapi
use windows/stringapiset

export fn main() {
    var a := array { 102, 0, 57, 0 }
    print.print_int(shlwapi.StrCmpLogicalW(a, stringapiset.wide("f10")))
}
```

<!-- build windows docs/book/code/c/no-wide.oro -->
```
oro: main, line 7: `windows/shlwapi`.StrCmpLogicalW's `where` is false at a call: `windows/shlwapi`.StrCmpLogicalW requires psz1(len(psz1) - 2) == 0, which does not hold
```

`a` is `f9` with no end, and C would have read on through memory until two zero bytes turned
up. The part that fails is the one it says: the last unit is 57 and 0, and its first byte should be
0 too. It is [§27.3](#a-string-for-c)'s `nulfree` again, for units of two bytes.

Nobody writes those tables by hand. Four definitions of `windows/stringapiset` go between a
program's text and Windows' wide one: `wide(s)` makes the table, with its zero; `units(b)`
counts a table's units up to the zero; `narrow(b, n)` is the text of its first n units; and
`read(t)` copies a wide text that Windows made and lent.

<!-- file docs/book/code/c/wide.oro -->
```oro
use win/print
use windows/shlwapi
use windows/stringapiset

fn after(a ∈ String, b ∈ String) (0..1) where nulfree(a) && nulfree(b) {
    if shlwapi.StrCmpLogicalW(stringapiset.wide(a), stringapiset.wide(b)) > 0 { 1 } else { 0 }
}

export fn main() {
    w = stringapiset.wide("né")
    n = stringapiset.units(w)
    print.print_int(n)
    ignore(print.print_str(stringapiset.narrow(w, n)))
    print.print_int(after("file9.txt", "file10.txt"))
    print.print_int(after("file10.txt", "file9.txt"))
}
```

<!-- run windows docs/book/code/c/wide.oro -->
```
2
né
0
1
```

`né` is three bytes in the program, where `é` takes two, and two units in UTF-16. It goes
there and comes back the same. `StrCmpLogicalW` is the comparison Explorer sorts a folder by:
it reads the digits in a name as a number, so `file10.txt` comes after `file9.txt`, which no
comparison of letters would say. It has no `A` form, and before the four definitions no
program here could call it.

`wide`'s result says `len(w) % 2 == 0` and that its last two bytes are zero, in its `ensure`,
which is how the call's `where` was proven with nothing written at the call.

### A text that Windows makes and the compiler frees

One more kind of wide text has to be met, because every program that talks to Office or to a
script engine meets it. A **BSTR** is UTF-16 with its length stored in front of it, in memory
that one function of Windows makes, `SysAllocString`, and another must free, `SysFreeString`.
The name is short for *Basic string*: it came from Visual Basic, whose strings knew their
length, and COM's automation took it over in the 1990s. Forgetting the second call is the
classic leak of that whole world.

`windows/bstr` declares the kind with [§26.8](memory.md#when-memory-is-given-back)'s word on its ending call, so there is nothing to
forget:

<!-- part targets/win32/bstr.oro -->
```oro
    pub fn free(b ∈ Text) () implicit where b ↦ _ { host stmt call SysFreeString stdcall lib "oleaut32" }
```

<!-- file docs/book/code/c/bstr.oro -->
```oro
use win/print
use windows/bstr

export fn main() {
    case bstr.of(array { 104, 0, 105, 0 }) {           // "hi" in UTF-16: two bytes a unit, the low one first
        'some(t) -> {
            n = bstr.size(t)
            ignore(print.print_int(n))
            var units := array { 0 : _ ∈ 0..3 }
            if n >= 4 { bstr.copy(t, units, 4) }
            ignore(print.print_int(units[2]))
        }
        'none -> ()
    }
}
```

<!-- run windows docs/book/code/c/bstr.oro -->
```
4
105
```

Four bytes, and the third is `i`. The program never says `free`. The compiler does, once on
each path, after the text's last use: after the copy where there is one, and in the other arm
of the `if` where there is none.

<!-- gen windows docs/book/code/c/bstr.oro -->
```llvm
…
  call void @RtlMoveMemory(ptr %.c20, ptr %v1, i64 %v25)
  call void @SysFreeString(ptr %v1)
…
  call void @SysFreeString(ptr %v1)
…
```

`copy` is checked like every call here. It copies the first n bytes, and owes that the buffer
and the text have as many, `n <= len(d) && n <= extent(b)`. The `if n >= 4` is what proves the
second, since `size`'s header says its answer is that length. And a program that frees the text itself and reads it after is refused,
as the clipboard's was:

<!-- file docs/book/code/c/no-freed.oro -->
```oro
use win/print
use windows/bstr

export fn main() {
    case bstr.of(array { 104, 0, 105, 0 }) {
        'some(t) -> {
            bstr.free(t)
            ignore(print.print_int(bstr.size(t)))
        }
        'none -> ()
    }
}
```

<!-- build windows docs/book/code/c/no-freed.oro -->
```
oro: main: what `windows/bstr`.of gives is read after `windows/bstr`.free, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)
```

---

## 27.10 Your own functions, called from C

Everything so far in this chapter was this language calling C. The other direction is an `export`.
On Go, JavaScript and Java an export is a function of that host's, called by that host's code. On
Windows the compiler's output is a native program or library, so **an export is a C function**:
whatever calls it, C, C++, Rust, C#, does so by the C calling convention, and passes what C can
pass.

That decides what an export may take and return, because C's integers are its fixed widths,
`int64_t` and smaller, and C has no integer of any size. Inside a Windows program there is one: a
value past the word is a table of 64-bit digits with its sign and size in the last entry (chapter
7, [§7.10](integers.md#above-the-word)). That table is the program's own arrangement of memory, not a type a C caller has.

**Inside a program, nothing changes.** A `main` takes nothing, so no caller passes it anything, and
it computes with integers of any size:

<!-- file docs/book/code/c/big-inside.oro -->
```oro
use io

fn fact(n ∈ 0..1000) (Nat) {
    loop i = 1, acc = 1 {
        i <= n -> again(i + 1, acc * i)
        else   -> acc
    }
}

export fn main() {
    io.print_int(fact(30))
}
```

<!-- run windows docs/book/code/c/big-inside.oro -->
```
265252859812191058636308480000000
```

Reading a number of any size from a file or the console is the same: it arrives as bytes, and is
taken apart and computed with inside.

**An export whose integers are words is a plain C function**, `int64_t` in and out:

<!-- file docs/book/code/c/export-word.oro -->
```oro
export fn square64(n ∈ -3037000499..3037000499) (-2^63..2^63-1) { n * n }
```

<!-- gen windows docs/book/code/c/export-word.oro -->
```llvm
define i64 @c_square64(i64 range(i64 -3037000499, 3037000500) %v0) #0 {
```

A C program declares it `int64_t c_square64(int64_t n);` and calls it.

**An export cannot take an integer of any size.** `Int` is every integer, and on Go this function
takes Go's `*big.Int`. On Windows there is no such C type to receive, so it is refused, saying how to
make it a word:

<!-- file docs/book/code/c/no-export-int.oro -->
```oro
export fn square(n ∈ Int) (Int) { n * n }
```

<!-- gen windows docs/book/code/c/no-export-int.oro -->
```
oro: square, line 1: its parameter n ∈ Int is any integer, and an entry point of target windows takes no integer above its word: its callers are C's, and C has none (K(ℕ*) is this program's own). Bound it, `where n <= …`, or give it a range inside the word
```

<!-- gen go docs/book/code/c/no-export-int.oro -->
```go
func CSquare(v0 *big.Int) *big.Int {
```

**A result past the word is the program's own numeral.** Declare the result `Int`, `Nat` or any
range above the word, and the export compiles on Windows; on Go it returns a `*big.Int`:

<!-- file docs/book/code/c/export-int.oro -->
```oro
export fn fact(n ∈ 0..30) (Int) {
    loop i = 1, acc = 1 {
        i <= n -> again(i + 1, acc * i)
        else   -> acc
    }
}
```

<!-- gen windows docs/book/code/c/export-int.oro -->
```llvm
define nonnull dereferenceable(8) align 8 ptr @c_fact(i64 range(i64 0, 31) %v0) #0 {
```

<!-- file docs/book/code/c/export-nat.oro -->
```oro
export fn fact(n ∈ 0..30) (Nat) {
    loop i = 1, acc = 1 {
        i <= n -> again(i + 1, acc * i)
        else   -> acc
    }
}
```

<!-- gen windows docs/book/code/c/export-nat.oro -->
```llvm
define nonnull dereferenceable(8) align 8 ptr @c_fact(i64 range(i64 0, 31) %v0) #0 {
```

Both return a pointer, `ptr`, to the program's own table of digits: `acc * i` passes the word and
the double word, and is held as the integer it is ([chapter 7](integers.md), [§7.9](integers.md#the-other-half-of-the-word-and-a-famous-bug)). A C caller can call it, and then
holds memory in a format this book does not promise to keep: the digits' base, their order, where
the sign is and who frees the table are this compiler's choices today, written down nowhere a C
header could say. So treat it as not for C callers.

In one table:

| an export's integer | Go, JavaScript, Java | Windows |
|---|---|---|
| a range inside the word | the host's integer, `int`, `number`, `long` | `int64_t` |
| a parameter of any size, `Int`, `Nat`, `5..` | the host's big integer | refused |
| a result past the word, declared `Int`, `Nat` or a range | the host's big integer | a pointer to the program's own digits |

So on Windows you can write any program, and any library whose functions take and give words. What
you cannot write yet is a library that hands integers of any size to C callers, or takes them from
them. That needs a format agreed at the boundary, the number as a C struct of its digits and their
count, or as its decimal text, and it will be chosen when a program asks for one.

---

## 27.11 What is not here

**A pointer that may be left out can only be left out.** A pointer to a struct that may be `NULL`, as
`CreateFileA`'s security attributes, is `Option(ptr)`, and `'none` is all a program has for it ([§27.4](#a-handle-is-a-type-of-its-own)): the
struct itself is not passed there yet. And a window class's background may be a system colour instead of a brush,
`(HBRUSH)(COLOR_WINDOW + 1)` in C, a small number where a handle goes, which `Option(HBRUSH)` does not
allow. Windows' pseudo-handles, `HWND_TOPMOST` and the like passed where `SetWindowPos` takes a
window, are not built either.

**When a pen may be deleted.** A pen, a brush or a font is selected into a device context and drawn with,
and it must not be deleted while it is there: the one before it is selected back first. The compiler asks
that each be deleted once ([§27.5](#a-struct-is-a-record)), and not that it be out of every device context by then. C's short form
`DeleteObject(SelectObject(dc, old))` is refused: what `SelectObject` answers is any object the context
had, and the line does not say that it is the program's. Select the old one back, then delete the pen by its own name.

**A struct's other pointers.** A pointer to another struct that may be `NULL` is not built, nor is an array of
anything but bytes inside a struct. A list of strings Windows hands back, an environment block, is not read into the program
either.

**A table of structs of several types.** A table of records is C's array of structs where the struct's
fields are all of one C type, as `POINT`'s are ([§27.5](#a-struct-is-a-record)). A struct that holds an `int` beside a `float`
has fields at widths of their own, and a table of them is refused where it is declared.

**Text from an `A` function stays bytes.** A window's text comes back as a table of bytes proven to be a
C string ([§27.9](#text-from-windows)), and goes out as it is, to a file or back to Windows. Taking it into a `String`
needs its bytes read in Windows' code page, and is not built. The `W` form of the same function
answers a wide text, which `narrow` does read into a `String` ([§27.9](#text-from-windows)); no program of this chapter
asks a window for one.

**A wide text is not a `String`'s representation.** A program's strings are UTF-8, and it declares
UTF-8 its code page, so the `A` functions take them unchanged. A `W` function takes a copy that `wide`
makes ([§27.9](#text-from-windows)), at each call.

**An integer of any size at a Windows export.** A parameter of any size is refused, and a result
past the word is returned as the program's own table ([§27.10](#your-own-functions-called-from-c)). A boundary format for C callers waits on a program that needs it.

---

## 27.12 What other languages do

| | a C function is declared | a struct | a pointer and a count | an out-parameter | a callback |
|---|---|---|---|---|---|
| C | by `#include`, the prototype | the struct | two arguments, unrelated | a pointer, by hand | a function pointer |
| Go | cgo, or `syscall` with every argument a `uintptr` | a Go struct, laid out by hand to match | `unsafe.Pointer(&b[0])`, `uintptr(len(b))` | `uintptr(unsafe.Pointer(&n))` | `syscall.NewCallback` |
| Rust | `extern "C"`, or generated from the SDK (`windows-sys`) | `#[repr(C)] struct` | `b.as_ptr(), b.len()` | `&mut n` | `extern "C" fn` |
| C# | `[DllImport]`, P/Invoke | `[StructLayout]` | an array, marshalled | `out int n` | a delegate, marshalled |
| Java | Panama's `Linker`, or JNI in C | a `MemoryLayout`, by hand | a `MemorySegment` | a segment for one value | an upcall stub |
| Python | `ctypes` | `ctypes.Structure` | `(c_char * n).from_buffer(b)` | `byref(n)` | `CFUNCTYPE` |
| here | by its prototype, in its header's module, checked against the SDK | a record and its C layout, checked against the C compiler | one table | a result | a `fn` at a field whose set is a callback's |

Rust's `windows-sys` is the nearest: it is generated from the same SDK metadata, so its prototypes
cannot drift from Microsoft's. The difference is what happens at the call. There, `b.as_ptr()` and
`b.len()` are two values that the programmer keeps in agreement, inside `unsafe`. Here they are one
value, and there is no `unsafe`: every shape a pointer may take is one the compiler can check.

---

## What to remember

- **A C function is declared by its prototype** and called as C writes it, `call F(x, s, len(s),
  &r, NULL)`; how the arguments travel is derived from the processor's convention.
- **A pointer and its count are one table**, or a part of one, `b[lo:hi]`, its bounds proven.
- **A table of a C type's elements is C's array of them**: integers of C's widths, floats, doubles,
  and records whose fields are of one C type, `Array(POINT)`. Whole numbers written in a table are
  floats where C wants floats; a table C fills is of C's floats, read whole by `num.numbers(S, t)`.
- **An out-parameter is a result**: `&r` in the call, `(r, ok) = F(…)` in the program.
- **A C string is a `String` proven `nulfree`**: a literal by its characters, anything else by a test.
- **A handle is a type of its own**, C's `HWND__*`, its one operation `==` within its kind; a failed
  call's handle is `'none`, the declaration's `niche`, and a handle that may be `NULL` is an `Option`.
- **A promise Windows makes about a buffer is an `ensure` with a `∀`**, believed with its page's
  sentence kept as evidence: `GetWindowTextA`'s text is a C string of r bytes.
- **A C struct is a record** with a C layout, `repr RECT c(left, top, right, bottom)`, passed by
  address `&rc` or by value, each as the processor requires: one source, 32- and 64-bit Windows.
- **A buffer inside a struct is a table field**, its size `= len(m)` in the layout, claimed to fit
  its C type; the call fills a copy, which comes back with the struct.
- **A list of C strings inside a struct is a table of strings**, or of pairs; each piece is proven
  non-empty and free of 0, and the call writes C's double-0 form.
- **A pointer that may be `NULL` is an `Option`**: `'none` is `NULL`, and a handle Windows writes back
  is `'none` when it wrote `NULL`.
- **One C function with many meanings is many declarations**, each at its constant.
- **A window procedure is a `fn` at a struct's field**, its state a `var` in the block that runs the
  message loop.
- **Your own export is a C function**: its integers are words, `int64_t`; an integer of any size
  works inside a program and does not cross to a C caller.
- **What Windows lends is given back once, on every path, and a `main` that ends is such a path.**
  A program that stops, by `abandon` or a trap, owes nothing.
- **A handle is closed once, where the call that gave it succeeded**: `ensure (r != 0 ⇒ h ↦ _)` says
  where. What another function ends, a heap or an event log, is a set of its own, and `CloseHandle`
  does not take it.
- **A BSTR is freed by the compiler**, after its last use: its ending call is declared `implicit`.
- **Declarations are read against the Windows SDK**, so a wrong type fails before any program.

## Not built yet, and the decisions

[§27.11](#what-is-not-here) lists what a program meets as missing. Behind it, decided or being decided:

- **A kind for every class of window** ([§27.4](#a-handle-is-a-type-of-its-own)): the rich edit control, a file search and a
  block of global memory have theirs; a button, a list, a status bar and the rest are plain
  window handles still, and a message for one can be sent to another.
- **A reader for every message that carries an address** ([§27.7](#a-function-windows-calls)): the ones the programs here
  meet are declared, a few of several hundred.
- **Windows' text as a `String`**, and the `W` functions' UTF-16.
- **An integer of any size across an export** ([§27.10](#your-own-functions-called-from-c)).
- **Other C libraries.** Everything here is Win32. The same declarations would describe any C
  library; there is no Linux or macOS target to link one on.

The decisions behind the chapter, each with what was rejected: a program that ends has given
back what it borrowed
([ADR 0302](../decisions/0302-a-program-that-ends-has-given-back.md)), and a kind the compiler
ends ([0292](../decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md));
a handle is closed where the call that gave it succeeded
([0306](../decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)), and what another
function ends is a kind ([hkinds-2026-12-27](../../gauntlet/results/hkinds-2026-12-27.md)); what a C
struct owns is said of its part ([0305](../decisions/0305-a-c-struct-owns-what-its-parts-own.md)),
which no program of this chapter shows yet;
a C function is declared by its
prototype and the call derived from the platform's rules
([ADR 0094](../decisions/0094-a-c-function-is-declared-by-its-prototype-and-the-c-abi-is-derived.md),
[0118](../decisions/0118-a-c-calls-arguments-are-a-linear-term-over-its-parameters.md),
[0131](../decisions/0131-an-out-parameter-is-a-result.md),
[0132](../decisions/0132-a-c-functions-pointer-and-count-are-one-segment.md)); Win32 by header
([0126](../decisions/0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md)) and
the family of Windows targets
([0122](../decisions/0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md)); a C
string ([0091](../decisions/0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md),
[0163](../decisions/0163-a-list-of-c-strings-is-a-prefix-codes-concatenation.md),
[0168](../decisions/0168-a-buffer-holding-a-c-string-is-one.md)); a handle
([0146](../decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md));
a program has no addresses
([0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md)); a struct is a
record with a layout ([0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md),
[0129](../decisions/0129-a-struct-parameter-is-its-prototype.md),
[0130](../decisions/0130-const-t-star-is-the-calls-ref-x.md),
[0136](../decisions/0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md),
[0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)); one function,
many messages ([0141](../decisions/0141-a-family-member-is-its-c-function-at-a-constant.md)); the
window procedure and what a window keeps
([0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md),
[0199](../decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md));
a function Windows calls during a call
([0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md));
what a window procedure is lent with a message, and which messages a program sends
([0200](../decisions/0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md), with
[callback-lent-research.md](../callback-lent-research.md)); a handle's kind by what it is a
handle of ([0201](../decisions/0201-a-handle-of-what-follows-it-is-a-kind.md));
the toolchain, which needs only LLVM
([0167](../decisions/0167-the-windows-toolchain-is-a-function-of-the-triple.md),
[0169](../decisions/0169-an-import-library-is-a-function-of-the-program.md)); C's `float`, and
a struct answered
([0291](../decisions/0291-a-format-within-f64-is-a-set-held-as-a-double.md), measured in
[float-2026-12-24](../../gauntlet/results/float-2026-12-24.md)); UTF-16 as a table of bytes
([winfour-2026-12-24](../../gauntlet/results/winfour-2026-12-24.md)); a table of a C type's
elements as C's array of them, and what C writes read by one door
([0323](../decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md),
[0322](../decisions/0322-a-table-of-cs-floats-is-checked-at-the-door.md), measured in
[ctables-2026-12-31](../../gauntlet/results/ctables-2026-12-31.md), where the cost of laying a
thousand points side by side is about a quarter of a microsecond).

That a `pure` function which answers a struct is called at all was finding 377 in the
[index](README.md), mended in
[numbersets-2026-12-25](../../gauntlet/results/numbersets-2026-12-25.md). That `/` of two negative
`int`s was the implementation's choice is the C standard of 1989, §3.3.5, and that it rounds
toward zero the standard of 1999, §6.5.5. Surrogate pairs came with Unicode 2.0, in 1996.

The limit on a process's handles is in Mark Russinovich's *Pushing the Limits of Windows: Handles*, of
2009: the Executive's ceiling is 16 × 1024 × 1024, less what it keeps for itself. The sentence on
`FindClose` is in Microsoft's page for `FindFirstFile`. That the refusal about the console's handle once
named a private definition is finding 393 in the [index](README.md).

Shimrat's Algorithm 112 is in the *Communications of the ACM* 5(8), August 1962, page 434, and
Hacker's certification in 5(12), December 1962, page 606; that the algorithm is the earliest
printed crossing test, and had a bug, is Eric Haines's *Point in Polygon Strategies* (1994, in its web edition). The
two fill modes are Microsoft's page for `SetPolyFillMode`, their numbers the SDK's `wingdi.h`, and
the six floats of a matrix its page for `D2D_MATRIX_3X2_F`. What writing the section met is findings
418 to 421 in the [index](README.md).

---

Next: [chapter 28](processes.md), Processes. Many things at once, with nothing shared.
