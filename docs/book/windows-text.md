# 79. Text from Windows

Text that comes from Windows is Windows' own until the program has made it a text of its own, and
what Windows lends must be given back. This chapter is about both: reading text, the clipboard,
handles that have to be closed, UTF-16, and a text the compiler frees.

The examples are in [code/c/](code/c/). `go run docs/book/check.go docs/book/windows-text.md` re-runs every block.

## 79.1 Text from Windows

[§75.3](c.md#a-string-for-c) sent a string to C. The other way, Windows fills a buffer with a C string and says
how long it is. `GetWindowTextA` copies a window's text into a buffer, and its page says the count
it returns is "the length, in characters, of the copied string, not including the terminating null
character". A C string's length is the position of its first 0, so that sentence is a claim about
the buffer, and the declaration states it as [chapter 46](proofs.md)'s `∀`:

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
be the buffer as it was given ([§66.1](declarations.md#a-declaration-is-believed)). A length is the same either way, so `len(b)` needs no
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
parameter takes either: a `String` with no 0 in it ([§75.3](c.md#a-string-for-c)), or a table with one, its first 0 ending
the string and the bytes after it ignored. What the table owes is that it holds a 0,
`∃ i ∈ 0..len(b) - 1 : b[i] == 0`, the `∃` of [chapter 46](proofs.md). Here the window's text names a file to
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

A call with a part of a buffer, `t[8:40]` ([§75.1](c.md#writing-to-the-console-the-way-c-does)), gets the promise about that part: its 0 at
`t[8 + n]`, which is proven, and not at `t[n]`, which is refused (`examples/logic/segment.oro`).

### Text that Windows lends: the clipboard

Everything so far filled a buffer of the program's. The clipboard works the other way. Windows
holds the text in a block of its own memory, and a program that wants it must ask for the block
to be *locked*, read it, and *unlock* it. Between the two calls the block stays where it is.
After the unlock, Windows may move it or free it, and the address the program was given points
at whatever is there next.

That is a pair of calls with a rule between them, and C states the rule in prose. Here it is in
the two declarations, with [chapter 72](memory.md)'s symbol:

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
that answers a handle has to say that it gives one. `CreateFileA` does, in [§75.4](c.md#a-handle-is-a-type-of-its-own), `ensure r ↦ _`, and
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

[§75.4](c.md#a-handle-is-a-type-of-its-own) said that a handle is a type of its own, so that a window is no device context. The same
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

It is [§75.4](c.md#a-handle-is-a-type-of-its-own)'s refusal, word for word, and nothing was added to the language for it. With the heap's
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
0 too. It is [§75.3](c.md#a-string-for-c)'s `nulfree` again, for units of two bytes.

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

`windows/bstr` declares the kind with [§74.2](points-to.md#when-memory-is-given-back)'s word on its ending call, so there is nothing to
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

## What to remember

- **What Windows lends is given back once, on every path, and a `main` that ends is such a path.**
  A program that stops, by `abandon` or a trap, owes nothing.
- **A handle is closed once, where the call that gave it succeeded**: `ensure (r != 0 ⇒ h ↦ _)` says
  where. What another function ends, a heap or an event log, is a set of its own, and `CloseHandle`
  does not take it.
- **A BSTR is freed by the compiler**, after its last use: its ending call is declared `implicit`.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#calling-c).

Next: the two reference pages, [Coming from another language](languages.md) and [What is not built](not-built.md).
