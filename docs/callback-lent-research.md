# What a callback is lent: a message's `lParam`

2026-12-01, for hamza's decision ("go ahead. show me the options with examples in the research note"). **Decided the same day** (hamza: "I agree
to the recommendations. D it is. before anything is built. show me what changes in the surface"); the surface, and four corrections of this note, are §11. **Built**: ADR 0200, [lent](../gauntlet/results/lent-2026-12-01.md). Every program below
was compiled and run on this machine, x86_64 and i686 where it says both, over research layers of the target that stand for
what is not built ([experiments/lent](../experiments/lent/README.md)); what each prints or is refused with is quoted from the run. Nothing
here is built in the language.

**In short.** A window procedure is told `m`, `w` and `l`, and for some messages `l` is the address of memory Windows lends
until the procedure returns. Five options were written as programs:

| | option | the right program | an address made up | another message's `l` | an `l` kept and read later |
|---|---|---|---|---|---|
| A | readers that take the integer (C's, `windowsx.h`'s) | runs | **crash** | **crash** | **wrong answer** |
| B | `l` a kind of its own, as a handle is | runs | refused | **crash** | **wrong answer** |
| C | the message a variant, decoded before the procedure | runs | impossible | impossible | impossible |
| D | the message's membership a fact the reader asks for | runs | refused | refused | refused |
| E | nothing | no such program | | | |

A and B are unsound. C and D are sound, and **C is a library definition over D** while D is not one over C (§7). The
recommendation is D, and with it the same rule on what a program sends (§8), since the two are one family: today
`SendMessageA(h, 12, 0, 1234567)` compiles and crashes, after finding 213's fix as before it.

Four questions for hamza are in §10.

## 1. The question, and TinyRetroPad's answer to it

TinyRetroPad asks its edit control to tell it when the caret moves. The control sends WM_NOTIFY (78), and `l` is the
address of an `NMHDR`, whose `code` says which notification it is. The language cannot read it, so the program asks the
control for one kind of notification only, and takes any WM_NOTIFY to be it (`window.oro:247`, TinyRetroPad's translation, in its own
repository since 2026-12-21):

```oro
        m == wm_notify -> { caret_shown(s); 0 }
```

It works because there is one kind. A list view sends dozens, and a program with one must read `l`: which row was
selected is in an `NMLISTVIEW`, and nowhere else. That is the program of this note. Three more are lent memory in other
shapes, and one program has all four:

| message | `l` is | the program | shape |
|---|---|---|---|
| WM_NOTIFY 78, LVN_ITEMCHANGED −101 | `NMLISTVIEW*` | reads which row | read, after another read says which struct it is |
| WM_CREATE 1 | `CREATESTRUCTA*` | reads the width and the window's name | read, with a C string inside |
| WM_GETMINMAXINFO 36 | `MINMAXINFO*` | sets the least width, 400 | **written**, and Windows reads it |
| WM_COPYDATA 74 | `COPYDATASTRUCT*` | takes the bytes it was sent | a table whose length is beside its address |

The C program doing the four prints `create 300 name`, `width 400`, `selected 2`, `data 5 hello`, on both triples.

## 2. Who can say what `l` is

Whether a message's `l` may be trusted is a question about everyone who can send one. Measured: each of seven messages sent
and posted to a window by its own process and by another, with the integer 1234567 at `l`, the window printing what reached it.

| message | this process, `SendMessage` | this process, `PostMessage` | another process |
|---|---|---|---|
| WM_NOTIFY 78 | delivered, the integer | delivered, the integer | refused, error 5, sent or posted |
| WM_COPYDATA 74, WM_SETTEXT 12, WM_GETMINMAXINFO 36, WM_MEASUREITEM 44, WM_DRAWITEM 43 | delivered, the integer | refused, error 1159 (synchronous only) | sent: not delivered, Windows copies the memory and 1234567 has none; posted: refused |
| WM_USER + 1 1025 | delivered, the integer | delivered, the integer | **delivered, the integer** |

So, at a message Windows defines, an `l` that is no memory comes from **this program alone**; at a private one, 1024 and
up, from anyone. Hence:

> **Theorem 1.** Let every message this program sends or posts below 1024 have the memory its `l` says. Then at every
> activation with m < 1024, `l` is what m's page says it is, for the activation's whole extent.

Its premise is about the program and is what §8 closes. Its conclusion is Windows' promise, the declaration's (ADR 0022).

## 3. What it is, in the algebra

**The family.** A message number m has its parameters' meaning P(m) and its answer's R(m). What a window procedure is, is
Π(m). P(m) → R(m), equivalently one function from Σ(m). P(m); C erases the sum to three integers, `(m, w, l)`. Reading an
erased sum is a partial function d_k : UINT × WPARAM × LPARAM ⇀ P(k), defined where the triple is a message of the number k.
`SendMessageA`'s members are the same family read the other way (ADR 0084's P5, 0141): e_k : P(k) → the triple. **d_k ∘ e_k = id,
and d_k's domain is e_k's image.** An integer says nothing of whether it is in an image.

**The memory.** Theorem P says what a call is lent: the view l ↦ v for the call's extent. Here its roles are swapped, the
host lending to the program: at k's activation the program holds l ↦ S_k, and gives it back when it returns. So the
fact is **region-typed, the activation the region** (Tofte and Talpin): it is true in this activation and in nothing
after. Read-only memory is a fraction of the view; `MINMAXINFO` is all of it.

**What each option lacks** is then a matter of which of the two it states. A reader is sound exactly where both hold: the
triple is a message of k, and it is this activation's.

## 4. Option A: a reader takes the integer

`windowsx.h`'s way, and cgo's: the target declares `notice(l)` and `listview(l)`.

```oro
        m == 78 -> {
            n = lent.notice(l)
            if n.code == 2^32 - 101 {               // LVN_ITEMCHANGED
                v = lent.listview(l)
                if v.uNewState == 2 { s.sel := v.iItem }
            }
            0
        }
```

It runs and prints 2. So do these compile, each with one thing changed:

```go
            n = lent.notice(1234567)                // exit 0xc0000005
```
```oro
        m == 78 || m == 5 -> { n = lent.notice(l)   // WM_SIZE's l is a width and a height: exit 0xc0000005
```
```go
            s.kept := l                             // in the procedure, and after the window is gone:
    n = lent.notice(s.kept)                         // prints `something else`: what is now where the notice was
```

The last is the worst: no crash. This is what finding 213 closed, with a name.

## 5. Option B: `l` is a kind of its own

A handle is a host type with no arithmetic, so nothing makes one (ADR 0146). Let the procedure's `l` be a `LENT`.

```oro
fn step(s ∈ S inout, h ∈ HWND, m ∈ UINT, w ∈ WPARAM, l ∈ LENT) (LRESULT)
```

- `lent.notice(1234567)` is refused: *an integer literal is Int, but LENT is required here*.
- `m == 78 || m == 5 -> { n = lent.notice(l)` compiles: exit 0xc0000005. The kind is of the whole family and says nothing of m.
- `s.kept := 'some(l)`, read later, compiles and prints `something else`. A handle outlives the call; memory does not.
- And every program that reads `l` as the integer it usually is (WM_SIZE's width, WM_MOUSEMOVE's point) converts it.

It states neither fact. Making it second-class, so that it may not be stored, would state the second, and the first not.

## 6. Option C: the message is a variant

ADR 0190 item 2's composition: a claim over a set the host has not is given f̂ = s ∘ f ∘ r, the host's encodings composed around
the program's function. Here r is the decoding, done once, before the procedure runs:

```oro
pub set Event = 'itemchanged(lent.NMLISTVIEW) ∪ 'other

    case event.event(m, l) {
        event.'itemchanged(v) -> {
            if v.uNewState == 2 { s.sel := v.iItem }
            0
        }
        event.'other -> winuser.DefWindowProcA(h, m, w, l)
    }
```

Its expansion runs and prints 2. There is nothing to get wrong: no reader takes an address, and what the program has is a value.
What it costs is elsewhere:

- **Which variant?** Windows has hundreds of messages and any library adds its own. A set fixed by the target is a list nobody
  finishes (Wadler's expression problem), and a set the program chooses is a claim made per program and per window class, with the decoding
  generated from it: a construct.
- **It copies before it is asked**, every message's struct at every activation, unless the decoding is inlined (here it is).
- **The answer is not one set.** WM_GETMINMAXINFO's is the struct written back, WM_COPYDATA's a Boolean: R depends on m, so the
  function is not from a sum to a set but a dependent product, and the variant needs a second one, its answers', matched to it tag by tag.
- **A table's length** (WM_COPYDATA's) has no place in a payload but a fresh table.
- It needs §8 as D does: its decoder believes `m`, whoever sent it.

## 7. Option D: the reader asks for the fact, and the logic has it

State both facts as one, **a predicate nobody can compute**: `message(m, w, l)`, "this triple is the message of this activation". It is
assumed of the procedure's parameters, by its claim, and nothing else gives it. Each reader asks for it and for its own number:

```oro
    set WNDPROC = fn(h ∈ HWND, m ∈ UINT, w ∈ WPARAM, l ∈ LPARAM) (r ∈ LRESULT) where message(m, w, l)

    fn notice(m, w, l) (NMHDR) where message(m, w, l) && m == 78 ensure r.code == 2^32 - 101 ⇒ changed(l)
    fn listview(m, w, l) (NMLISTVIEW) where message(m, w, l) && m == 78 && changed(l)
    fn set_minmax(m, w, l, v ∈ MINMAXINFO) where message(m, w, l) && m == 36
```

The program is C's, and the guards it already writes are the proofs:

```oro
        m == 36 -> {
            mm = lent.minmax(m, w, l)
            lent.set_minmax(m, w, l, mm with { ptMinTrackSize : record { x : 400, y : mm.ptMinTrackSize.y } })
            0
        }
        m == 78 -> {
            n = lent.notice(m, w, l)
            if n.code == 2^32 - 101 {
                v = lent.listview(m, w, l)
                if v.uNewState == 2 { s.sel := v.iItem }
            }
            0
        }
        m == 74 -> {
            var b := array { 0 : _ ∈ 0..63 }
            n = lent.data(m, w, l, b)
            …
```

**This was run in the logic as it is today.** A pure host operation is already an uninterpreted symbol of it (ADR 0178's congruence), so
`message` was declared as one, never called, and the two claims that have no place to be written yet, a callback's
`where` and an `ensure` with `⇒`, were stood for by one call each. The program with all four messages compiles and prints

```
300        WM_CREATE: the width
4  110     the window's name: its length, and 'n'
5  111     WM_COPYDATA: the bytes' count, and the last, 'o'
2          WM_NOTIFY: the row selected
1          WM_GETMINMAXINFO: the window is wider than it was made
```

on both triples, as C's does. And each of these is refused, by the decision that decides every `where`:

| the program, one thing changed | refused |
|---|---|
| `lent.notice(m, w, 1234567)` | *requires message(m, w, 1234567) == 1 && m == 78 at a call, which does not follow* |
| `m == 5 -> { n = lent.notice(m, w, l)` | *requires message(m, w, l) == 1 && m == 78* |
| `lent.listview(m, w, l)` with no test of the code | *requires … && changed(l) == 1* |
| `lent.minmax(m, w, w)` | *requires message(m, w, w) == 1 && m == 36* |
| `s.kept := l`, and `lent.notice(78, 0, s.kept)` later | *main: requires message(78, 0, l) == 1* |

> **Theorem 2.** `message` is uninterpreted, and the procedure's facts hold it at (m, w, l) alone. So Γ ⊢ message(t) exactly when Γ ⊢
> t = (m, w, l). *Proof.* Interpret it as {(m, w, l)}: every model of Γ's other facts extends, and there message(t) is false wherever t ≠ (m, w, l).
> The other way is congruence. ∎ No integer passes for an address unless it is proven to be that one, and the proof is about equality of integers, which
> is what the logic decides.

> **Theorem 3 (extent).** Let the symbol be indexed by its activation, message_a, a fresh at each λ's entry. Then no fact of one activation is
> about another. *The index is needed, and is not in what was run*: a slot's invariant `message(78, 0, s.kept)` would be assumed at the next
> activation, where the memory is gone. No rule here carries such a fact today (a slot's facts between two reads are unread); the index makes it
> a theorem and not an accident, and it is the planted fault.

**C is a definition over D**, and the other way is none: `event(m, w, l) where message(m, w, l)` is five lines of a library, exhaustive over the messages that
program wants and open to the next. D needs no list of messages: a reader is declared beside its struct, with its page's sentence, as
a member of `SendMessageA` is today.

**It is the form the rest waits for.** A protocol across calls is what ADR 0084 keeps `↦` in a `where` for, and has not had: the struct
`FindTextA` keeps (P4), `GlobalLock`'s memory until `GlobalUnlock` (ADR 0191 item 3's last part), a `CommandLine` without a kind of its
own. Each is an uninterpreted predicate given by one call, asked by another, and, where it ends, not preserved by a third. Only the last part is new,
and no program here needs it.

**A read is a copy.** What a reader answers is a record, a value, so nothing lent escapes (pointers-research's D2). Measured on `WM_NOTIFY` sent to
the program's own window, 2,000,000 times, three rounds: the message alone 40.0–41.3 ns, read in place 41.3–41.9, two structs copied out 42.1–43.3: 1 to
2 ns of 41.

## 8. The other direction: what a program sends

Theorem 1's premise. These compile today and were run:

| | |
|---|---|
| `SendMessageA(h, 12, 0, 1234567)`, WM_SETTEXT | 0xc0000005 |
| `SendMessageA(h, 13, 64, 1234567)`, WM_GETTEXT | 0xc0000005 |
| `SendMessageA(edit, 176, 1234567, 0)`, EM_GETSEL, whose address is at `w` | 0xc0000005 |
| `SendMessageA(listbox, 384, 0, 1234567)`, LB_ADDSTRING | 0xc0000005 |
| `SendMessageA(header, 4613, 0, 1234567)`, HDM_LAYOUT, a control's own message above 1024 | 0xc0000005 |
| `SendMessageA(static, 1025, 0, 1234567)`; 32769 to a static, an edit and a header control | 7, no harm |

A number says nothing of whose message it is: 4613 is a header's and 1025 may be anyone's. **0x8000–0xBFFF, WM_APP's range, is the application's own**,
by its page ("messages available for use by applications"), and no control reads it. So:

- **`SendMessageA` and `PostMessageA` take m ∈ 32768..49151.** Run: the first four rows refused (*parameter m is declared in 32768..49151, and a call passes 12*), the WM_APP programs unchanged.
- **Every other message is a member**, `SendMessageA` at its constant with its own parameters (ADR 0141), as 14 already are.
- **`DefWindowProcA(h, m, w, l)` asks `message(m, w, l)`**: a procedure forwards what it was given, as every one here does. One program
  forwards a message it made up, and calls the member instead.
- **`DispatchMessageA(msg)` asks that `GetMessageA` gave it**, the same predicate on its record.

TinyRetroPad sends seven messages as raw integers and would declare them as members (WM_SIZE, WM_COMMAND, WM_GETTEXTLENGTH, EM_SETSEL, EM_SETEVENTMASK,
EM_EXLIMITTEXT and one by a variable number); the tests' `WM_USER + 1` becomes `WM_APP + 1`.

Without §8, D is still refused every false address but one: a program that sends itself WM_NOTIFY at an integer and then reads it, with every check passed. So
the two are one decision.

## 9. Option E, and what D would cost

**E, nothing**, is what there is: programs that need `l` are not written, and the ones that can work around it do. Its price is
every common control, and drag and drop, owner drawing, `WM_CREATE`, `WM_WINDOWPOSCHANGING`.

**D costs**:

1. A callback's claim with a `where`, assumed at the λ. A λ's own header has one (j.md §2.4), a set of functions has not: *"where" begins no form of a target file*.
2. An uninterpreted predicate a declaration can name. It has no new word in either spelling of §10's third question.
3. A host `ensure` that is an implication, and that names another module's operation by its import: both refused or lost today.
4. The index a (Theorem 3), with its fault.
5. The readers: copies by `RtlMoveMemory`, each struct's layout already derived and checked (ADR 0128).
6. §8's domains, with seven members and the tests' numbers.

A bound on what it does not do: a struct that holds an address (`NMLISTVIEW`'s none; `CREATESTRUCTA`'s `lpszName`) is read by a reader of its own (`name`), as §7's program
does; a variant of structs by a code inside (`NMHDR.code`) is `ensure`'s implication, one per code a program reads; and `NMLVDISPINFO`, where the program
answers with the address of **its** text, is lending outward for longer than a call: P4's `kept`, not this.

## 10. For hamza

1. **Which option.** Recommended: **D**. It is the one that states the two facts a read needs and no more; the guards a program writes anyway are its proofs; C is definable over it; and it is ADR 0084's
   own form, whose other uses wait for the same thing.
2. **The sending side with it** (§8): `SendMessageA` and `PostMessageA` raw only in WM_APP's range, every other message a member. Recommended: **yes, in the same step**: without it Theorem 1 has no
   premise. It refuses programs that compile today, the tests' `WM_USER + 1` among them.
3. **How the predicate is written.** No new word is needed in either:
   - (a) a **set with no elements listed**, and membership: `set MESSAGE = host …` over triples, `(m, w, l) ∈ winuser.MESSAGE`. A type is a set (ADR 0049), and this is one whose elements only Windows has;
   - (b) a **`spec` with no body**, `spec message(m ∈ UINT, w ∈ WPARAM, l ∈ LPARAM) (Bool)`, ADR 0145's word for what never prints, declared by the target as a host function is.

   Recommended: **(b)**. Both mean the same. (b) is a logic's symbol stated as one; (a) would make `set … = host` mean two things, a host's type and a predicate.
   ADR 0145's `spec` is not built, and a bodiless one is its least part.
4. **A read copies** (§7). Recommended: **yes**. A view read in place would have to be second-class through every binder, for 1 to 2 ns of 41.

## 11. The surface, and corrections

Nothing is built. Every form below was tried against the compiler of 8ebb0892, the last column its answer.

| | where | form | today |
|---|---|---|---|
| S1 | a target file | `spec message(m ∈ UINT, w ∈ WPARAM, l ∈ LPARAM) (Bool)`, no body | *"spec" begins no form of a target file* |
| S2 | a target file | `set WNDPROC = fn(…) (r ∈ LRESULT) where message(m, w, l)` | *"where" begins no form of a target file* |
| S3 | a target file | `call RtlMoveMemory(&n, l, size(n))`, the layout's size | *a C call's arguments end with `)`* |
| S4 | a program | `winuser.message(m, w, l)` in a `where`, an `ensure` or an `assert`, and nowhere else | no such name |

S3 is needed because the windows family is one set of files: `NMHDR` is 24 bytes on x86_64 and 12 on i686, so no constant can be written there. An integer
at a pointer argument, and `&n`, are taken already.

S4's "nowhere else" is Theorem 3 in the surface: in an `invariant`, or in a binder's `set { … : φ }`, the fact would be kept from one
activation to the next, so it is refused there, and the symbol needs no index.

**Corrections.**

1. **No `⇒` is needed, nor a predicate for each code.** A `spec` may have any set: `spec code(m, w, l) (UINT)`, `notice … ensure n.code == code(m, w, l)`, and
   `listview … where message(m, w, l) && m == 78 && code(m, w, l) == 2^32 - 101`. Run: the program prints what it did, on x86_64, and
   with the test reversed it is refused. §9's item 3 loses its first half.
2. **The window's `step` needs no new line** in its header: it is inlined where its claims need the caller's facts (P4), and run so. With
   `where winuser.message(m, w, l)` it is kept a function, and run so too.
3. **TinyRetroPad sends eleven messages raw, not seven**: `tell(e, m)` sends five. In the repository there are 51 raw sends, 20 of them `WM_USER`'s.
4. **`DispatchMessageA`'s claim is not decided today**, even for the loop every program writes: its `where` reads the fields of a struct passed by address, and
   the decision does not see through the encoding. Found by running it; the build has to add it.

## 12. Two declarations whose domain is not stated, and a third

hamza agreed to §11's surface (2026-12-01: "agree. anymore questions for me?"). Asking what it would still trust, ten programs were run on both triples.

1. **A member is sound only for its window's class.** `richedit.ExLineFromChar(w, 1234567)` with w a tooltip: 0xc0000005 on both. 1078 is
   EM_EXLINEFROMCHAR to a rich edit control, whose `l` is a character's index, and TTM_SETTOOLINFOW to a tooltip, whose `l` is an address. Below 1024 and at
   the common controls' own ranges a number is one message; from 1024 to 0x7FFF it is its class's. So §8's "every other message a member" needs the class.
   - *A kind for each class*, run: `set RICHEDIT = host "RICHEDIT__*"`, the members' `w ∈ RICHEDIT`, `richedit.window(e)` its HWND. The right program prints 15 on both
     triples, and the tooltip is refused: *w is HWND, but RICHEDIT is required here*. What makes one must fix the class: `call CreateWindowExA(xs, "RICHEDIT50W", …)`, a C string
     constant among a C call's arguments, refused today (*a C argument is a parameter, a constant, &x, …*).
   - *A claim on the class's name*, `where c == "RICHEDIT50W"`, run: outside the decided fragment, even for the same literal twice.
   - *A `spec class(w)`*, true for a window's life: a record's field that holds the window would need it in its set, and a
     separation inside a former is refused today. Not run.
2. **A dialog's template is bytes Windows interprets.** `DialogBoxIndirectParamA` of 18 bytes that promise 200 controls: 0xc0000005 on both. With one promised and none given it answered
   -1, and with none promised, 5. Its set is a language of byte tables no `where` here states.
3. **`FindTextEx`'s text needs its UTF-16 0**, and `array { 97, 0, 98, 0 }` compiles; it answered -1. A `where` on the field's last two bytes states it, and needs no decision.
