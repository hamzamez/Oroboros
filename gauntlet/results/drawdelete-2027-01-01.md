# What is made to draw with is deleted: pens, brushes, fonts, regions, bitmaps, palettes, device contexts, icons and metafiles

2027-01-01, branch `gdi`. A Windows program that makes a pen and never deletes it is refused, as one that forgets `CloseHandle` is ([ADR 0306](../../docs/decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)); so is one that deletes it twice, or draws with it after. hamza decided it on 2027-01-01. It is declarations and their evidence: no word of the language and no line of the compiler.

## What is declared

A function makes one and gives it, `ensure r ↦ _`; ends one, `where h ↦ _`; or is lent one for the call, `ensure h' ↦ _`. Each says so by a row of `gauntlet/stdlib/win32/prose_gdi.tsv`, with its page's word or the rule it goes by, or by hand above the generator's line. Counted over the declarations of `targets/win32`, a function's forms apart, of device contexts, GDI's six kinds, icons, metafiles, color spaces and GL's contexts:

| | before | now |
|---|---:|---:|
| give one | 1 | 120 |
| end one, or take it over | 1 | 21 |
| are lent one, and say so | 281 | 416 |

- **One `DeleteObject` takes any of the six**, each kind inside `HGDIOBJ` by an axiom. It is not enough: the compiler asks for an end of exactly the kind that was made, so with `DeleteObject` alone a forgotten pen was accepted. `windowsx.DeletePen` and its five siblings are declarations of their own now, each a call of `DeleteObject`.
- **A context made is a kind of its own**, `wingdi.MADEDC` in `HDC`, so `DeleteDC` of `GetDC`'s is refused.
- **What the system takes over is taken**: `SetWindowRgn`, `GetDCEx`'s region, `SetSystemCursor`, and a class's brush by `RegisterClassA_brush`.
- **What is given in some cases only has a form for them**, seven in all, listed in the folder's [README](../stdlib/win32/README.md), "What is drawn with".

## Programs

61 files of the examples, of the book's and of the acceptance programs name a module that this touches. Each was compiled with the declarations of before and of now. Two leaked and were mended: `examples/win/ink.oro`, a device context and a bitmap, and `examples/win/picture.oro`, a device context and two bitmaps. Both were run before and after, and print the same. The rest have the outcome they had. `cmd/build/polygonroom_test.go` never deleted its context, and does. Two tests asked `PrintDlgA` for no context, and call `PrintDlgA_null`. Chapter 27 said that a program which never deletes its region builds; it shows the refusal now.

TinyRetroPad compiles as it is, and was not run. The raylib project names no module of Windows.

## What failed first

- **A handle given to a call that says nothing is refused, and not let go**: "may keep a part of it … it could not then be given up". So `SetWindowRgn` takes its region, where it was first left to say nothing.
- **Menus were declared and taken back.** `SetMenu` and `AppendPopupA` take a menu over, and a right program goes on changing it after, by `CheckMenuItem`. Said as taken, that is refused.
- **`GetDC`'s context was a kind of its own at first**, and `docs/book/code/c/dc.oro` was refused, by the third fault below.
- **`where wc.hbrBackground ↦ _` of a field that is an `Option` is refused at every call**, "an Option is several values where one is wanted". `RegisterClassA_brush` takes a record of its own, `WNDCLASSA_brush`, whose brush is there.
- **Drawing functions were silent**: `Polygon`, `Polyline`, `PolyBezier`, `PlgBlt`, `TabbedTextOutA` and others said nothing of their context, so a context drawn on by one could not be deleted. `ink.oro` found the first. A script that lists every silent one found the rest.
- **TinyRetroPad's `FormatRange` was silent**, and its context from the printer's dialog was refused. It is lent now. Its page speaks of "cached information" that `FormatRangeDone` frees, and not of the context: a judgement.

## Three faults of the compiler, found and not mended

**An end that takes a wider set is no end** (`TakenBy`, `emit/taken.go`: the exact kind alone). This is accepted, and nothing closes the session, since `WdsCliClose` takes `WDSHANDLE`, a set with four kinds in it:

```oro
use windows/wdsclientapi
export fn main() {
    (s, r) = wdsclientapi.WdsCliCreateSession(array { 65, 0, 0, 0 }, 'none)
    if r >= 0 { case s { 'some(h) -> (); 'none -> () } } else { () }
}
```

Its four kinds are the only ones of `targets/win32` given with no end of their own kind, but for an apartment, a stream and an XML reader, which were not looked at.

**What a call answers is taken for what it was given**, even where the declaration says that nothing of it was kept (`call` in `ir/goes.go`, and `known` in `ir/taken.go` judges the answer by the argument). So after `old = SelectPen(dc, p)`, with `p` and `dc` the program's own, what is in `old` may be deleted, a stock pen; and `LoadIconA`'s icon, which is shared, may be destroyed:

```oro
use windows/winuser
export fn main() {
    case winuser.LoadIconA('none, "x") { 'some(h) -> ignore(winuser.DestroyIcon(h)); 'none -> () }
}
```

An argument that is lent back, `h' ↦ _`, should not flow into the answer: about four lines. `LoadIconA`'s instance says nothing yet and would need its row. `DeleteObject(SelectObject(dc, old))`, C's way of one line, would then be refused though it is right.

**A value stands for `'some` of itself at its own kind and not at a wider one** (`embedded`, `eval/embed.go`: `have != want`). This is refused, with a message about a `case` the program has not, and it is right:

```oro
use windows/wingdi
export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(d) -> { ignore(wingdi.GetDeviceCaps(d, 12)); ignore(wingdi.DeleteDC(d)) }
        'none -> ()
    }
}
```

`GetDeviceCaps('some(d), 12)` is accepted. It is a right program that this step refuses. When it is mended, `GetDC`'s context can be a kind of its own, and `ReleaseDC` of one made is refused.

## Paid and bought

| | |
|---|---|
| language, compiler | none |
| evidence | 217 rows in one file; the drafted functions are 8,133, one fewer, `GetIconInfoExA` being written by hand |
| run time | not measured. A cast of no effect, `getelementptr i8, p, 0`, is gone from each selection and deletion; a printed name's hash changes with a declaration |
| code size | the two mended programs are of the size they were, to the block |
| compile time | not timed, owed: a check was running |
| proofs | unchanged in the programs compiled |
| refusals | new: each object forgotten, on one path too, ended twice, read after its end; `DeleteDC` of a window's context; `PrintDlgA` asked for no context |
| rule made less general | none |
| names | nine casts private to `windowsx` are gone, needless since the axioms; eight forms are new, and `WNDCLASSA_brush` |

## Not built

- **An object deleted while a context has it.** Its page forbids it and nothing asks. It would take the context's state: `SelectObject(d, h)` leaves `d` holding `h`, a view `d ↦ h` as `ensure k ↦ h` gives today for a log's handle, but one that the next selection of the same kind replaces. So a view with a place for each of five kinds, written again by a call, where a view now is made once and ended once; and what `SelectObject` answers would be the last view's object, which the second fault must be mended for.
- **Menus, image lists, accelerator tables**, and the contexts kept until another call: `wglMakeCurrent`, `BeginBufferedPaint`, `DrawDibBegin`, `ICDrawBegin`.
- **What no page settled**: `SHCreateShellPalette`, `GetMetaFileA`, `FixBrushOrgEx`, `ColorMatchToTarget`, `TTCharToUnicode`.
- **Where `SetWindowRgn` fails** the region is still the program's, by its page, and is lost.
- **Rule E is a judgement**, that a library is lent a handle for the call alone.

## Tests

New: `TestWhatIsDrawnWithIsDeleted` (`cmd/gen`), 35 programs, 12 accepted and 23 refused, each refusal held to its reason; `TestAPenIsDrawnWithAndDeleted` (`cmd/build`), which builds and runs on both of Windows' targets, its thousand rounds leaving no object by Windows' own count, and a thousand with the giving taken out of `CreatePen`'s declaration. `TestEveryKindGivenHasItsEnd` reads the new rows too.

Run by name, and passing: those two; in `cmd/gen` the tests of locks, of other kinds and of a struct's fields; in `cmd/build` those of points, polygons, inline arrays, table fields, variants' tags, handles, ink, the picture, the displays, doubles, `PrintDlgA` and the end of `main`; in `gauntlet/stdlib` the drafts', the hand declarations', what is lent, the callbacks, the counts, the listing, the survey's and clang's; in `emit` the layouts and the inventory; in `cmd/check` the two of comments and planted faults, and `planted`. Chapter 27: 185 blocks, none failed. No whole check was run, and the emission baseline is not accepted.
