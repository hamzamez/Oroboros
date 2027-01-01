# 78. Functions Windows calls

A program with a window does not call Windows so much as get called by it. This chapter is about
one C function that means many things, the procedure Windows calls for each message, a function
it calls during one call, and a function of the program's own that C may call.

The examples are in [code/c/](code/c/). `go run docs/book/check.go docs/book/windows-calls.md` re-runs every block.

## 78.1 One function, many messages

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

## 78.2 A function Windows calls

A window receives its messages by calling a function the program gives it: the *window
procedure*. Every Windows program with a window has one. It is the one place in this book where a
function survives to run time ([chapter 28](staging.md) said a function may not outlive staging), and the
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
  `inout` ([chapter 18](state.md)). The cell lives as long as the block, and the block holds the message loop,
  so every message Windows delivers arrives while `s` exists. Windows may even call the procedure
  again from inside itself (some messages are sent, not posted), and each call reads the state the
  last one left.
- **`step` is an ordinary function**, checked as every other: `c < 1000` is what keeps `c + 1` in
  `clicks`'s set.

### What comes with a message

Sending is one direction. In the other, Windows hands the window procedure a message whose `l`
is an address, and the procedure must read there: a notification from a control says *the
details are in a struct, here*. A program has no addresses ([§75.4](c.md#a-handle-is-a-type-of-its-own)), so something has to license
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

It is a fact believed, as [chapter 65](targets.md)'s declarations are, and it is honest to say what it rests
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

The declaration says what the function does with it, `where fr ↦ _`. That is the fourth row of [§74.1](points-to.md#reading)'s table: the call takes the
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

## 78.3 A function Windows calls during one call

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

The `fn` is [chapter 65](targets.md)'s callback during the call, with one more step, because a C function is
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

`ordered` is [chapter 65](targets.md)'s promise ([§67.1](callbacks.md#a-function-the-host-calls)). Windows documents that it passes "the handle to each window, in turn":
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

## 78.4 Your own functions, called from C

Everything so far in this chapter was this language calling C. The other direction is an `export`.
On Go, JavaScript and Java an export is a function of that host's, called by that host's code. On
Windows the compiler's output is a native program or library, so **an export is a C function**:
whatever calls it, C, C++, Rust, C#, does so by the C calling convention, and passes what C can
pass.

That decides what an export may take and return, because C's integers are its fixed widths,
`int64_t` and smaller, and C has no integer of any size. Inside a Windows program there is one: a
value past the word is a table of 64-bit digits with its sign and size in the last entry (chapter
7, [§36.3](word.md#above-the-word)). That table is the program's own arrangement of memory, not a type a C caller has.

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
the double word, and is held as the integer it is ([chapter 5](integers.md), [§37.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)). A C caller can call it, and then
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

## What to remember

- **One C function with many meanings is many declarations**, each at its constant.
- **A window procedure is a `fn` at a struct's field**, its state a `var` in the block that runs the
  message loop.
- **Your own export is a C function**: its integers are words, `int64_t`; an integer of any size
  works inside a program and does not cross to a C caller.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#calling-c).

Next: [chapter 79](windows-text.md), Text from Windows.
