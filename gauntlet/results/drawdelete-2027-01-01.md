# What is made to draw with is deleted: pens, brushes, fonts, regions, bitmaps, palettes, device contexts, icons and metafiles

2027-01-01, branch `gdi`. A Windows program that makes a pen and never deletes it is refused, as one that forgets `CloseHandle` is ([ADR 0306](../../docs/decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)); so is one that deletes it twice, or draws with it after. hamza decided it on 2027-01-01. It is declarations and their evidence, no word of the language, and three faults of the compiler that they found, mended.

## What is declared

A function makes one and gives it, `ensure r ↦ _`; ends one, `where h ↦ _`; or is lent one for the call, `ensure h' ↦ _`. Each says so by a row of `gauntlet/stdlib/win32/prose_gdi.tsv`, with its page's word or the rule it goes by, or by hand above the generator's line. Counted over the declarations of `targets/win32`, a function's forms apart, of device contexts, GDI's six kinds, icons, metafiles, color spaces and GL's contexts:

| | before | now |
|---|---:|---:|
| give one | 1 | 120 |
| end one, or take it over | 1 | 21 |
| are lent one, and say so | 281 | 416 |

- **One `DeleteObject` ends any of the six**, each kind inside `HGDIOBJ` by an axiom. `windowsx.DeletePen` and its five siblings are declarations of their own, each a call of `DeleteObject`, and the message of a pen forgotten names both.
- **Two kinds of device context**, both in `HDC`: one made, `wingdi.MADEDC`, which `DeleteDC` alone ends, and a window's, `winuser.WINDOWDC`, which `ReleaseDC` alone ends. So `DeleteDC` of `GetDC`'s and `ReleaseDC` of one made are refused. `BeginPaint`'s is a plain `HDC`, as before, and neither takes it.
- **What the system takes over is taken**: `SetWindowRgn`, `GetDCEx`'s region, `SetSystemCursor`, and a class's brush by `RegisterClassA_brush`.
- **What is given in some cases only has a form for them**, seven in all, listed in the folder's [README](../stdlib/win32/README.md), "What is drawn with".

## Programs

62 files of the examples, of the book's and of the acceptance programs name a module that this touches. Each was compiled for both of Windows' targets with the declarations and the compiler of now: 45 are accepted, 16 are the book's refusals, each for its reason, and one is a file of declarations. Two leaked and were mended: `examples/win/ink.oro`, a device context and a bitmap, and `examples/win/picture.oro`, a device context and two bitmaps. Both were run before and after, and print the same. The rest have the outcome they had, and none is refused by the compiler's three mends. `cmd/build/polygonroom_test.go` never deleted its context, and does. Two tests asked `PrintDlgA` for no context, and call `PrintDlgA_null`. Chapter 27 said that a program which never deletes its region builds; it shows the refusal now.

TinyRetroPad compiles as it is on both targets, and was not run. The raylib project names no module of Windows. The 321 files of the corpus that name a module of Go emit the same text, or are refused with the same words, by the compiler of before the three mends and of now.

## What failed first

- **A handle given to a call that says nothing is refused, and not let go**: "may keep a part of it … it could not then be given up". So `SetWindowRgn` takes its region, where it was first left to say nothing.
- **Menus were declared and taken back.** `SetMenu` and `AppendPopupA` take a menu over, and a right program goes on changing it after, by `CheckMenuItem`. Said as taken, that is refused.
- **`GetDC`'s context was a kind of its own at first**, and `docs/book/code/c/dc.oro` was refused, by the third fault below. It is one again, and the program is taken.
- **`where wc.hbrBackground ↦ _` of a field that is an `Option` is refused at every call**, "an Option is several values where one is wanted". `RegisterClassA_brush` takes a record of its own, `WNDCLASSA_brush`, whose brush is there.
- **Drawing functions were silent**: `Polygon`, `Polyline`, `PolyBezier`, `PlgBlt`, `TabbedTextOutA` and others said nothing of their context, so a context drawn on by one could not be deleted. `ink.oro` found the first. A script that lists every silent one found the rest.
- **TinyRetroPad's `FormatRange` was silent**, and its context from the printer's dialog was refused. It is lent now. Its page speaks of "cached information" that `FormatRangeDone` frees, and not of the context: a judgement.

## Three faults of the compiler, found, and mended in the same step

| | what was wrong | now | planted fault |
|---|---|---|---|
| **an end that takes a wider set was no end** | a session of `WdsCliCreateSession` forgotten was accepted, since `WdsCliClose` takes a set with the session's kind in it, and ends were sought of the exact kind | what ends a set ends each kind in it, and a refusal names every end | `emit.PlantTakenExactly` |
| **what a call answers was taken for what it was given** | with the pen and the context the program's own, what `SelectObject` answers could be deleted, a stock pen; and `LoadIconA`'s shared icon destroyed | an answer is the program's to end only where the declaration says `ensure r ↦ _` | `ir.PlantAnswerIsItsArgument` |
| **a value stood for `'some` of itself at its own kind alone** | `wingdi.GetDeviceCaps(d, 12)` of a context made was refused, a right program | at a wider kind too | `eval.PlantOptionOfItsKind` |

Each fault has its test in `cmd/gen/heldwithin_test.go`. The first two were wrong programs accepted in main too ([wrong-answers.md](../../docs/wrong-answers.md)).

**One right form is refused by the second**, C's way of one line:

```c
DeleteObject(SelectObject(dc, old));
```

`SelectObject` answers what the context had, which is the program's pen here and a stock pen elsewhere, and its declaration says nothing of it. Write the two apart, the pen ended by its own name:

```oro
ignore(wingdi.SelectObject(dc, old))
ignore(wingdi.DeleteObject(pen))
```

So too a completion port closed by what a second `CreateIoCompletionPort` answers, which its page says is the same handle. Main refused that one already. Close the port by the name that the first call gave it.

## Paid and bought

| | |
|---|---|
| language | none |
| compiler | 139 lines more and 19 fewer, in `emit`, `ir` and `eval` |
| evidence | 220 rows in one file; the drafted functions are 8,133, one fewer, `GetIconInfoExA` being written by hand |
| run time | not measured. A cast of no effect, `getelementptr i8, p, 0`, is gone from each selection and deletion; a printed name's hash changes with a declaration |
| code size | the two mended programs are of the size they were, to the block |
| compile time | not timed, owed: a check was running |
| proofs | unchanged in the programs compiled |
| refusals | new: each object forgotten, on one path too, ended twice, read after its end; `DeleteDC` of a window's context, and `ReleaseDC` of one made; what a call answered and did not give, ended; `PrintDlgA` asked for no context |
| rule made less general | one: what a call answers is no more its argument, so `DeleteObject(SelectObject(dc, old))` is refused |
| names | nine casts private to `windowsx` are gone, needless since the axioms; eight forms are new, and `WNDCLASSA_brush` |

## Not built

- **An object deleted while a context has it.** Its page forbids it and nothing asks. It would take the context's state: `SelectObject(d, h)` leaves `d` holding `h`, a view `d ↦ h` as `ensure k ↦ h` gives today for a log's handle, but one that the next selection of the same kind replaces. So a view with a place for each of five kinds, written again by a call, where a view now is made once and ended once; and what `SelectObject` answers would be the last view's object, which nothing says today.
- **Menus, image lists, accelerator tables**, and the contexts kept until another call: `wglMakeCurrent`, `BeginBufferedPaint`, `DrawDibBegin`, `ICDrawBegin`.
- **What no page settled**: `SHCreateShellPalette`, `GetMetaFileA`, `FixBrushOrgEx`, `ColorMatchToTarget`, `TTCharToUnicode`; and who closes what `OpenTransactionManager`, `CreateResourceManager`, `CreateEnlistment`, `FindDebugInfoFile` and `SymFindDebugInfoFile` answer, so that closing it is refused, as in main.
- **Where `SetWindowRgn` fails** the region is still the program's, by its page, and is lost.
- **Rule E is a judgement**, that a library is lent a handle for the call alone.

## Tests

New: `TestWhatIsDrawnWithIsDeleted` (`cmd/gen`), 40 programs, 13 accepted and 27 refused, each refusal held to its reason; `TestAPenIsDrawnWithAndDeleted` (`cmd/build`), which builds and runs on both of Windows' targets, its thousand rounds leaving no object by Windows' own count, and a thousand with the giving taken out of `CreatePen`'s declaration. `TestEveryKindGivenHasItsEnd` reads the new rows too.

`cmd/gen/heldwithin_test.go` has a test for each fault of the compiler, with its planted fault.

Run by name after the compiler was mended, and passing: those, and in `cmd/gen` the tests of locks, of a device context, of other kinds and of a struct's fields; in `cmd/build` that of determined fields; in `gauntlet/stdlib` those of the drafts, of the kinds given, of what is lent, of the prototypes and of the counts. Chapter 27: 185 blocks, none failed.

Run before it only, and passing then: in `cmd/build` those of points, polygons, inline arrays, table fields, variants' tags, handles, ink, the picture, the displays, doubles, `PrintDlgA` and the end of `main`; in `gauntlet/stdlib` the callbacks, the listing, the survey's and clang's; in `emit` the layouts and the inventory; in `cmd/check` the two of comments and planted faults, and `planted`. No whole check was run, and the emission baseline is not accepted.
