# 75. Calling C

[Chapter 65](targets.md) declared a host's function by writing the host's own text: `host expr "strings.Index(${s},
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

The examples run on Windows, and need the Windows target ([chapter 65](targets.md)). They are in
[code/c/](code/c/). `go run docs/book/check.go docs/book/c.md` re-runs every block.


## 75.1 Writing to the console, the way C does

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

## 75.2 The declaration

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
after the call, which is C's `const` in the prototype ([§66.1](declarations.md#a-declaration-is-believed)), and `s' ↦ _` says the memory is given back:
`WriteFile` keeps no pointer into it, nor the handle, `h' ↦ _`, which matters when the handle is to be closed
([§79.1](windows-text.md#text-from-windows)). Together they make the call a *read* of `s`, so a buffer can be written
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
`DWORD` declared where the SDK has a pointer fails before any program meets it. [Chapter 65](targets.md) said a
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

## 75.3 A string for C

C has no strings. It has a pointer to bytes, and the string ends at the first byte that is 0. So a
string with a 0 inside, U+0000, is cut short by every C function that reads it, and a file name
`"notes\0.exe"` opens `notes`. [Chapter 8](text.md) called a string with no U+0000 in it `nulfree`, and a C
string parameter says so:

<!-- part targets/win32/libloaderapi.oro -->
```oro
    pub fn GetModuleHandleA(p ∈ String) (r ∈ Option(minwindef.HMODULE)) where nulfree(p) ensure p' ↦ _ { host expr call GetModuleHandleA stdcall lib "kernel32" niche NULL }
```

Its answer, `Option(minwindef.HMODULE)` and `niche NULL`, is [§75.4](#a-handle-is-a-type-of-its-own)'s, and `ensure p' ↦ _` is [chapter 72](memory.md)'s:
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
[chapter 44](claims.md)'s rule: a condition is a fact in its branch. The string itself is passed as it is, with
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

`GetModuleHandleA` answers an `Option` ([chapter 23](failures.md)): `'some(m)`, the library's handle, or `'none`,
which is how Windows says "no such library", its C `NULL`. The next section is why.

## 75.4 A handle is a type of its own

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

`host "…"` is [chapter 65](targets.md)'s: a type the host defines, named as the host names it. Two kinds are one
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
`CreateWindowExA` does. The program meets it as [chapter 23](failures.md)'s `case`, and so cannot forget it:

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
lent to a call for as long as it runs ([§75.2](#the-declaration)), and released when nothing reads it. An address Windows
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

**A handle's one operation is `==`, with a handle of its own kind.** [Chapter 5](integers.md)'s `==` is integer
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

## What to remember

- **A C function is declared by its prototype** and called as C writes it, `call F(x, s, len(s),
  &r, NULL)`; how the arguments travel is derived from the processor's convention.
- **A pointer and its count are one table**, or a part of one, `b[lo:hi]`, its bounds proven.
- **An out-parameter is a result**: `&r` in the call, `(r, ok) = F(…)` in the program.
- **A C string is a `String` proven `nulfree`**: a literal by its characters, anything else by a test.
- **A handle is a type of its own**, C's `HWND__*`, its one operation `==` within its kind; a failed
  call's handle is `'none`, the declaration's `niche`, and a handle that may be `NULL` is an `Option`.
- **A promise Windows makes about a buffer is an `ensure` with a `∀`**, believed with its page's
  sentence kept as evidence: `GetWindowTextA`'s text is a C string of r bytes.
- **Declarations are read against the Windows SDK**, so a wrong type fails before any program.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#calling-c). What other languages do about it is in [Coming from another language](languages.md#calling-c).

Next: [chapter 76](structs.md), A struct is a record.
