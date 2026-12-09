# 24. A third program: a text editor

The ledger of [chapter 22](22-whole.md) and the word counter of [chapter 23](23-words.md) are
the same shape: start, read, compute, print, stop. Most programs people actually sit in front of
are not that shape at all. They open a window and then *wait*. Nothing happens until the user
presses a key or picks a menu, then a little happens, then they wait again, for hours.

This chapter reads one of those: a Notepad. It has a window, a menu bar, Open and Save dialogs,
Find and Replace, Go To, a font chooser, printing, word wrap and a status line that says
"Ln 2, Col 5". It is 1,087 lines in twelve files, [examples/trp/](../../examples/trp/), and it
is the largest program written in this language so far. Nothing in it is new; it is chapter 21
used in earnest. So this chapter does not read every line. It reads the five places where a
program that waits differs from a program that runs.

## Where it comes from

Dave Plummer worked at Microsoft in the 1990s and wrote, among other things, the Windows Task
Manager, at home, in his spare time, small enough to start when nothing else would. He has kept
the habit. Years later he published a complete windowed program in assembly language whose
whole point was its size, under a kilobyte. Matt Power took that program and grew it into a tiny
editor, and *TinyRetroPad* is a further fork of that: a working editor in the style of Notepad,
with all its menus, in one file of x86 assembly, 2,686 lines, which a compressing linker
squeezes into an executable of about 2.5 kilobytes.

It is a good program to translate for exactly that reason. Assembly has no types, no checks and
no structure but the author's discipline, so every assumption the original makes is invisible
in its source: that this register holds a window and not a menu, that this buffer is long
enough, that this message's parameter is an address that can be read. The translation's job
was to write each of those down as something the compiler can check, and to see how many would
turn out to be true.

Here are the two programs side by side, honestly:

| | TinyRetroPad | this chapter's |
|---|---|---|
| written in | x86 assembly, one file | this language, twelve modules |
| lines | 2,686 | 1,087 |
| the executable | about 2,500 bytes, compressed by its linker | 33,792 bytes, not compressed |
| built as | a 32-bit program | a 32-bit or a 64-bit program, from one source |
| what is checked before it runs | that it assembles | every claim in this chapter |

The original is about thirteen times smaller, and no part of this chapter argues otherwise. Its
author counted bytes, and a compiler that writes ordinary functions and an ordinary linker do
not. What the translation buys is the last row.

The chapter's excerpts are checked against the files by `go run docs/book/check.go
docs/book/24-window.md`. The program opens a window, so the check builds it and does not run
it. Checked 2026-12-07.

```bash
go run ./cmd/build -target=windows -o trp.exe examples/trp/trp.oro
```

<!-- build windows examples/trp/trp.oro -->
```
note: oro-main: 19 operation(s) or conversion(s) in the unsigned word
note: 25 of 25 integer operations bounded; 9 of 10 loop(s) proven terminating
```

---

## 24.1 A program that waits

Every program with a window has this loop at the bottom of its `main`, and has had since
Windows 1.0 in 1985:

<!-- part examples/trp/trp.oro -->
```oro
            loop running = true {
                !running -> ()
                else -> {
                    (msg, r) = winuser.GetMessageA('none, 0, 0)
                    if r > 0 {
                        theirs = case s.find { 'some(d) -> winuser.IsDialogMessageA(d, msg) != 0; 'none -> false }
                        if !theirs {
                            id = if msg.message == wm_keydown { window.accelerator(msg.wParam, down(17), down(16)) } else { 0 }
                            if id != 0 {
                                ignore(winuser.Command(h, id))
                            } else {
                                ignore(winuser.TranslateMessage(msg))
                                ignore(winuser.DispatchMessageA(msg))
                            }
                        }
                    }
                    again(r > 0)
                }
            }
```

`GetMessageA` is where the program waits. It returns when Windows has something to say: a key
went down, the mouse moved, the window must be redrawn. What it returns is a *message*, a small
struct ([chapter 21](21-c.md) §21.5), and a number `r` that is 0 only when the program has been
told to quit. `DispatchMessageA` hands the message back to Windows, which calls the window's own
function with it (§24.2). Then round again.

Two things are done to a message before it is dispatched, and both are about the keyboard. If
the Find dialog is open, it gets first refusal (`IsDialogMessageA`), so that Tab and Enter work
inside it. And if the message is a key going down, the program asks whether that key is a
*shortcut*:

<!-- part examples/trp/window.oro -->
```oro
pub fn accelerator(key ∈ 0..2^64-1, control ∈ Bool, shift ∈ Bool) (0..65535) {
    case {
        key == 114 -> menus.cmd_find_next
        key == 116 -> menus.cmd_time
        !control -> 0
        key == 78 -> menus.cmd_new
        key == 79 -> menus.cmd_open
        key == 83 -> if shift { menus.cmd_save_as } else { menus.cmd_save }
        key == 80 -> menus.cmd_print
        key == 70 -> menus.cmd_find
        key == 72 -> menus.cmd_replace
        key == 71 -> menus.cmd_goto
        else -> 0
    }
}
```

A table, read top to bottom ([chapter 5](05-choice.md)). 114 and 116 are the keys F3 and F5,
which need no Control. Below the third arm Control is known to be down, and the numbers are
letters: 78 is N, 79 is O, 83 is S. The answer is a *command number*, the same number the menu
item sends, so Ctrl+S and File › Save arrive at the program as one thing. That is the whole
idea of a command, and Windows has a resource format for exactly this table; TinyRetroPad
wrote it as a chain of compare-and-jump, and so does this.

Look at the bottom of the build's output for the loop's verdict: *0 of 1 loop(s) proven
terminating*. Of course not. The loop ends when Windows says the user has closed the window,
and no compiler can prove a user will. This is the one loop in the book that is unproven
because it is *not supposed* to stop.

## 24.2 The function Windows calls

A window is not drawn by the program's loop. Windows calls a function the program gave it,
once for every message, and that function's answer is the window's behaviour. Chapter 21
§21.7 built one; here is a real one, whole:

<!-- part examples/trp/window.oro -->
```oro
pub fn step(s ∈ State inout, fr ∈ commdlg.FINDREPLACEA inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) where winuser.message(m, w, l) {
    case {
        m == wm_create -> { create(s, h); caret_shown(s); 0 }
        m == s.find_msg && m != 0 -> {
            case s.edit { 'some(e) -> if find.on_message(fr, e) { s.find := 'none }; 'none -> () }
            0
        }
        m == wm_syscommand && w == menus.cmd_save -> {
            case s.edit { 'some(e) -> save(s, h, e); 'none -> () }
            0
        }
        m == wm_command -> {
            if (w >> 16) % 65536 == en_change {
                if !s.dirty { s.dirty := true; ignore(title.apply_title(h, path_of(s.path))) }
            } else {
                case s.edit { 'some(e) -> command(s, fr, h, e, w % 65536); 'none -> () }
            }
            0
        }
        m == wm_notify -> {
            n = winuser.Notify(m, w, l)
            if n.code == en_selchange { caret_shown(s) }
            if n.code == en_msgfilter {
                f = richedit.MsgFilter(m, w, l)
                if f.msg == wm_rbuttonup { ignore(menus.show_context(h)); 1 } else { 0 }
            } else { 0 }
        }
        m == wm_size -> { size(s, l & 65535, (l >> 16) & 65535); 0 }
        m == wm_destroy -> { winuser.PostQuitMessage(0); 0 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
```

Eight arms. The window was created: make its parts. A command arrived: do it. A part of the
window has news: read it. The window was resized: lay its parts out again. The window was
destroyed: tell the loop to stop. And the
last arm, for the several hundred messages this program has no opinion about, hands the
message to Windows' own default, which is what makes the window drag, resize, minimise and
close like every other window without one line here.

`m`, `w` and `l` are chapter 21's fossils: the message number and its two parameters, whose
meaning depends on the number. For `wm_size`, `l` is the new width in its low sixteen bits and
the height in the next sixteen, and the arm takes it apart with `&` and `>>`
([chapter 8](08-bits.md) §8.7). The masks are doing two jobs. They extract the fields, and they
prove to `size`, whose header says `w ∈ 0..65535`, that it is being called with numbers in that
range.

### What comes with a message

The `wm_notify` arm does something the others do not: it reads memory the program did not
make. When the edit control has news (the caret moved, a mouse button went up over the text),
it sends its parent this message with `l` holding an *address*, and at that address a small
struct saying which control and what news. `winuser.Notify(m, w, l)` is that struct, read.

Chapter 21 §21.4 said a program has no addresses, and this is the one place a number becomes
one. So look at what licenses it. `step`'s header ends in a `where` that is not about ranges:

```
where winuser.message(m, w, l)
```

`winuser.message` is declared in the target with no body. Nothing can compute it. It stands for
a sentence in Windows' documentation, *these three values are a message as Windows delivers
one*, and the only thing that can supply it is the set of functions Windows calls, which says
of every window procedure that its arguments satisfy it. `Notify`'s own header then asks for
two things: that fact, and `m == 78`, the number of `wm_notify`, which the arm's guard gives.
Take either away and the read is refused. Hand `Notify` a number of your own, as
`winuser.Notify(m, w, 1234567)`, and the fact is about a different triple and does not follow.

This is a declaration believed, of chapter 20's kind, and it is believed in exactly one place.
A window procedure that reads at `l` under the wrong message number, the commonest way such
code goes wrong, does not compile. The second read in the arm, `richedit.MsgFilter`, asks the
same fact and more: that the news is of the one kind whose struct is that shape.

What the arm does with the news is small. A moved caret updates the status line. A right
mouse button released over the text shows the context menu, and the arm answers 1, which tells
the control the click has been dealt with.

The first parameter of `step` is the part that had no counterpart in the ledger.

## 24.3 What a window remembers

A program that waits must remember things between one message and the next: is there a
document, has it been changed, is the status line showing. In C that is global variables. Here
there are none ([chapter 15](15-state.md)), and the state is a record:

<!-- part examples/trp/window.oro -->
```oro
set State = record {
    edit ∈ Option(richedit.RICHEDIT), bar ∈ Option(windef.HWND), find ∈ Option(windef.HWND), find_msg ∈ 0..2^32-1,
    path ∈ Array(0..255), dirty ∈ Bool, wraps ∈ Bool, shown ∈ Bool
}
```

Eight parts, and it is worth reading them as a description of the program. Three windows that
may or may not exist yet: the edit control that holds the text, the status bar, the Find
dialog. The first has a set of its own, `richedit.RICHEDIT`, and not the plain `windef.HWND` of
the other two. To Windows they are all window handles, and a message meant for an edit control,
sent to a status bar, means something else or nothing and may crash it. Here the functions that
talk to an edit control take a `RICHEDIT`, the only way to get one is to create that kind of
control, and `richedit.window(e)` gives back the plain handle for the things any window can do,
such as being moved. A message number Windows assigns at run time. The file's path. And three yes-or-no
facts: changed since saved, wrapping lines, showing the status bar.

The record lives in one `var` in `main`, and the function handed to Windows passes it along:

<!-- part examples/trp/trp.oro -->
```oro
    var s := record { edit : 'none, bar : 'none, find : 'none, find_msg : 0, path : array { 0 : _ ∈ 0..127 }, dirty : false,
        wraps : true, shown : false }
```

<!-- part examples/trp/trp.oro -->
```oro
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { window.step(s, fr, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "TinyRetroPad" }
```

`s ∈ State inout` in `step`'s header is a cell lent for the call (chapter 15 §15.6): `step`
may write it, and `s.dirty := true` in the `wm_command` arm writes the one in `main`. So the
program's whole memory is one named thing, and the only code that can change it is code that
was handed it. To find every place the "changed" flag is set, search for `dirty :=`. There are
three, and there cannot be a fourth that the search misses.

The three windows are `Option`s, and that is not caution for its own sake. Windows sends
`wm_size` to a window *while it is being created*, before `create` has run, when there is no
edit control to resize. The original handles this with a test for zero in the right places.
Here `s.edit` is `'none` until `create` stores a `'some`, and every use is a `case` that must
say what happens when it is not there yet. Forget one and the program does not compile:

<!-- part examples/trp/window.oro -->
```oro
fn size(s ∈ State inout, w ∈ 0..65535, height ∈ 0..65535) () {
    below = if s.shown && height > bar_height { bar_height } else { 0 }
    if below > 0 {
        case s.bar { 'some(b) -> ignore(winuser.SetWindowPos(b, 'none, 0, height - below, w, below, no_zorder)); 'none -> () }
    }
    case s.edit { 'some(e) -> ignore(winuser.SetWindowPos(richedit.window(e), 'none, 0, 0, w, height - below, no_zorder)); 'none -> () }
}
```

The layout is two lines of arithmetic: the status bar takes twenty pixels at the bottom if it
is shown and there is room, and the edit control takes the rest. `height - below` cannot go
negative, and the compiler knows why: `below` is 0, or it is 20 under a test that `height`
is more than 20.

## 24.4 One command

There are twenty-three commands, and they are one `case` of twenty-three arms and an `else` in
`window.command`. Most are one line, because the edit control does the work: Cut is *send the
edit control the message for cut*. Save is the one with something to decide:

<!-- part examples/trp/window.oro -->
```oro
fn save_at(s ∈ State inout, h ∈ windef.HWND, e ∈ richedit.RICHEDIT, p ∈ Array(0..255)) ()
    where len(p) == dialogs.cap && (∃ i ∈ 0..len(p) - 1 : p[i] == 0)
{
    if document.save_file(richedit.window(e), p) { named(s, h, p) }
}

fn save_as(s ∈ State inout, h ∈ windef.HWND, e ∈ richedit.RICHEDIT) () {
    case dialogs.pick_save('some(h), path_of(s.path)) {
        'some(p) -> if len(p) == dialogs.cap { save_at(s, h, e, find.ended(p)) }
        'none -> ()
    }
}

fn save(s ∈ State inout, h ∈ windef.HWND, e ∈ richedit.RICHEDIT) () {
    p = path_of(s.path)
    if p[0] == 0 { save_as(s, h, e) } else { save_at(s, h, e, p) }
}
```

Read `save` first. If the document has no name yet, its path is empty, `p[0] == 0`, and Save
is Save As. Otherwise write it where it lives.

`save_as` shows the dialog. `dialogs.pick_save` answers `'some(p)` with the path the user
chose, or `'none` if they pressed Cancel, and the second arm, `'none -> ()`, is the entire
handling of Cancel: nothing happens, and the document keeps the name it had. That sounds too
obvious to mention. TinyRetroPad's own Save As clears the document's name before showing the
dialog, so cancelling it leaves an untitled document where a named one was. Writing the
dialog as a function into *a path or nothing* made that bug awkward to write: there is no
moment at which the old name has been thrown away and the new one has not arrived.

`save_at` writes the file, and only **if that succeeded** renames the document and clears the
"changed" mark. A save that failed, on a full disk or a read-only folder, leaves the document
marked as changed, so closing the window will still ask.

Now the headers. `p ∈ Array(0..255)` is the path as bytes, and the `where` says two things
about it: it is exactly as long as the dialogs' buffer, and **somewhere in it there is a
0**. That second claim, `∃ i ∈ 0..len(p) - 1 : p[i] == 0`, is chapter 19's *for some*, and it
is what makes the bytes a C string that can be handed to Windows (chapter 21 §21.9). It is the
single most important sentence in the program. A path with no 0 in it, passed to
`CreateFileA`, would make Windows read on past the end of the buffer looking for one, which
is how the Morris worm got in ([chapter 10](10-text.md)). Every function that takes a path
demands the 0, every function that makes one proves it, and where the dialog fills the buffer
the proof is Windows' own documented promise, written on the dialog's declaration.

## 24.5 A dialog that stays

Open, Save As, Font and Print are dialogs that take over: the call returns when the user has
answered. Find is not. It stays open beside the document while the user edits, and each press
of *Find Next* must reach the editor. Windows does this in a way that is easy to get wrong:

<!-- part examples/trp/window.oro -->
```oro
        id == menus.cmd_find -> {
            fr.hwndOwner := 'some(h)
            fr.Flags := fr_down
            s.find := commdlg.FindTextA(fr)
        }
```

`FindTextA` returns at once, with the dialog showing. It has *kept the address* of the struct
`fr`, and for as long as the dialog is open, Windows will write what the user types into the
buffer inside that struct and then send the window a message saying *look*. If `fr` were a
local variable of this function, Windows would be writing into memory the program had already
given back. Chapter 21 §21.7 showed the declaration's word for this, `kept`, and the refusal
for a struct that does not live long enough. Here is where it lives:

<!-- part examples/trp/trp.oro -->
```oro
    var fr := record { hwndOwner : 'none, Flags : 1, lpstrFindWhat : alloc(array { 0 : _ ∈ 0..127 }),
        lpstrReplaceWith : alloc(array { 0 : _ ∈ 0..127 }) }
```

In `main`, beside the state, for the whole run. And the message that says *look* is the second
arm of `step`: its number is not a constant, it is assigned when the program starts
(`RegisterWindowMessageA`), kept in the state as `find_msg`, and compared for. `find.on_message`
then reads the struct, searches the document, and answers whether the dialog has just been
closed, in which case `s.find := 'none` forgets it.

That `'none` matters to §24.1's loop, which offers each keystroke to the dialog only while
`s.find` is `'some`. A handle kept after its window is gone is the Windows version of
chapter 15's aliasing, and the `Option` is how the program says, in one place, that it is gone.

## 24.6 The status line

Small, and the one place the program does arithmetic on text positions:

<!-- part examples/trp/status.oro -->
```oro
pub fn caret(edit ∈ richedit.RICHEDIT) (line ∈ 1..2^31-1, column ∈ 1..2^31) {
    (cr, g) = richedit.ExGetSel(edit)
    ignore(g)
    l = richedit.ExLineFromChar(edit, cr.cpMax)
    if l < 0 || l > 2^31 - 2 { (1, 1) } else {
        first = richedit.LineIndex(edit, l)
        (l + 1, if first < 0 || first > cr.cpMax { 1 } else { cr.cpMax - first + 1 })
    }
}

// UpdateStatus: the caret's line and column in the status window, where it is shown.
pub fn update_status(edit ∈ richedit.RICHEDIT, bar ∈ windef.HWND, shown ∈ Bool) (Bool) {
    if shown {
        (l, c) = caret(edit)
        winuser.SetWindowTextA(bar, "Ln " ++ decimal(l) ++ ", Col " ++ decimal(c)) != 0
    } else { true }
}
```

Ask the edit control where the selection ends, which line that position is on, and where that
line starts. The column is the difference. Each of those three questions is one message to the
control, and each answer is a number the control promises nothing about that a type can see.
So `caret` tests each one: a line number that is negative or absurd becomes line 1, a line
start that is past the caret becomes column 1. Those tests are why the result can be claimed
to be at least 1 and to fit in 32 bits, and they are the program admitting that it does not
know what a control it did not write will answer.

The text is built with `++` and `decimal`. TinyRetroPad calls `wsprintfA`, C's formatted
print, with a format string `"Ln %d, Col %d"` and a buffer of 64 bytes, and nothing checks
that the two numbers fit in 64 bytes or that there are two of them. They do and there are. The
difference is not that the original is wrong. It is that nothing but its author knows it is
right.

## 24.7 What the translation found

Writing the program down in a language that asks questions found three places where the
original's answer was not the one its author would have chosen:

- **Cancelling Save As lost the document's name** (§24.4).
- **Saving did not clear the "changed" mark.** Here a save that succeeds does, and one that
  fails does not.
- **A file name exactly as long as the path buffer** leaves no room for the 0 that ends it.
  Here such a name is not opened.

And it found one place where the *language* was not ready for the program. The original learns
of a right click and a moved caret by reading the struct that comes with a notification, as
§24.2 now does. For a while this translation could not. A program here has no addresses, and
there was no way to say "this number is an address, because Windows says so, for this message
only". So the first version learnt the same things from the messages' numbers alone, and was a
little less exact about where a right click counts. The missing sentence became a feature of
the language, the fact a window procedure's header states, and the program was changed back to
read what the original reads. The same work found that a message meant for one kind of window
could be sent to another, which is where `RICHEDIT` came from.

That is the traffic the book has been describing since chapter 7, in both directions, at the
size of a real program. An assumption the original left unwritten was written down and
checked, and three turned out to be false. And an assumption the language could not yet write
was the reason to extend it.

None of this is a criticism of a program whose purpose was to be small.

---

## What to remember

- **A program with a window is a loop that waits for messages and a function that answers
  them.** The loop is not meant to stop, and is the one loop a compiler should not prove.
- **What the program remembers between messages is one record in one `var`**, lent to the
  function Windows calls. Everything that can change it is handed it by name.
- **A part that may not exist yet is an `Option`**, and each use says what happens without it.
- **A command is a number**, whether a menu, a key or another window sent it.
- **A dialog is a function into an answer or nothing**, and Cancel is the arm that does
  nothing.
- **What Windows keeps must outlive the call**: a struct a dialog writes into lives in `main`.
- **A path is bytes with a 0 in them, and every function that touches one says so.**
- **An address arrives only with a message, and is read only under that message's number**,
  on a fact the procedure's header takes from Windows.
- **Test what a control answers.** A number from code you did not write is in the set you
  proved, not the set you hoped.

## Not built yet, and the decisions

Not built, and visible in this program:

- **A kind for every class of window.** The rich edit control has one; a status bar, a
  button and a list are still plain window handles, and a message for one can be sent to
  another.
- **A dialog laid out by the program** as a value, not as a table of bytes.
- **Windows' text as a `String`.** The document's text passes from the control to a file and
  back as bytes, and is never text to this program (chapter 21 §21.11).
- **A resource file**: an icon, a version, an accelerator table. The shortcuts are a function
  for that reason.
- **Any other windowing system.** The program is Windows' from its first line.

The decisions the program leans on: the window procedure is a function at a struct's field,
over a cell in scope
([ADR 0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md)),
and what a window keeps
([0199](../decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md));
a handle and its absence
([0146](../decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md),
[0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)); a buffer holding
a C string ([0168](../decisions/0168-a-buffer-holding-a-c-string-is-one.md)); a dialog as a
function into a path or nothing
([0165](../decisions/0165-a-sum-at-a-definitions-parameter-is-reduced-away.md)); a program has
no addresses ([0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md));
what a window procedure is lent with a message, and which messages a program may send
([0200](../decisions/0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md), with
[callback-lent-research.md](../callback-lent-research.md)); a handle's kind by its window's
class ([0201](../decisions/0201-a-handle-of-what-follows-it-is-a-kind.md)). The
results that record the translation, module by module, are
[trpdialogs](../../gauntlet/results/trpdialogs-2026-11-24.md),
[trpload](../../gauntlet/results/trpload-2026-11-25.md),
[trpdocument](../../gauntlet/results/trpdocument-2026-12-01.md) and
[trpwindow](../../gauntlet/results/trpwindow-2026-12-01.md).

---

This is the last chapter. The idea under all of them is small enough to say in a breath.
*Write what you mean: an integer, a set, a table, a failure. Let the compiler turn it into
what the host already does well. And have it prove, before the program exists, that the two
agree.*
