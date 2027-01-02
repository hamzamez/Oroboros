# 76. A struct is a record

C puts several values in one place and calls it a struct. This language has had that since Part 1,
and calls it a record ([chapter 13](records.md)). This chapter gives a record C's layout, and goes
through what a struct may hold: a buffer, an array, another struct, a list of strings, a pointer
that may be `NULL`.

The examples are in [code/c/](code/c/). `go run docs/book/check.go docs/book/structs.md` re-runs every block.

## 76.1 A struct is a record

Much of Windows takes structs. A rectangle is four `LONG`s, a point two:

<!-- part targets/win32/windef.oro -->
```oro
    pub set RECT = record { left ∈ winnt.LONG, top ∈ winnt.LONG, right ∈ winnt.LONG, bottom ∈ winnt.LONG }
    repr RECT c(left, top, right, bottom)
…
    pub set POINT = record { x ∈ winnt.LONG, y ∈ winnt.LONG }
    repr POINT c(x, y)
```

**`set RECT = record { … }` is [chapter 13](records.md)'s record**, nothing more. **`repr RECT c(left, top, right,
bottom)`** says how C lays it out: those fields, in that order, each where C's rules put it. A
record has no order ([§13.4](records.md#the-order-is-not-part-of-it)); a C struct has one, and this line is where it is stated. The compiler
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

The declaration takes the struct `inout`, [chapter 18](state.md)'s mode, so the call writes the `var` it is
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
0 and the list ended by a second 0 in a row ([chapter 8](text.md)'s list). In the record it is the pairs:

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

## What to remember

- **A C struct is a record** with a C layout, `repr RECT c(left, top, right, bottom)`, passed by
  address `&rc` or by value, each as the processor requires: one source, 32- and 64-bit Windows.
- **A buffer inside a struct is a table field**, its size `= len(m)` in the layout, claimed to fit
  its C type; the call fills a copy, which comes back with the struct.
- **A list of C strings inside a struct is a table of strings**, or of pairs; each piece is proven
  non-empty and free of 0, and the call writes C's double-0 form.
- **A pointer that may be `NULL` is an `Option`**: `'none` is `NULL`, and a handle Windows writes back
  is `'none` when it wrote `NULL`.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#calling-c).

Next: [chapter 77](c-tables.md), Structs and tables that C writes.
