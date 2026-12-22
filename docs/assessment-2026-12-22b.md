# Assessment: Go's library by eight workers, and what joining it found (2026-12-22)

Taken as hamza's request interrupts the plan set by [assessment-2026-12-22](assessment-2026-12-22.md): the rest of Go's standard library, in parallel, each package with its program, and everything tested together. Over eighty commits since main's 5398fdd0, most of them the workers'.

## 1. What was asked for, scored

| item | where it is |
|---|---|
| the library | **7,365 of 9,134 names in 161 packages**, 79 tests of programs, the walls by cause ([stdmerge](../gauntlet/results/stdmerge-2026-12-22.md)) |
| the last plan's 1, pairs of Win32 | **Done** for a device context; `CloseHandle`, `EndPaint` and `CloseClipboard` do not fit, for hamza ([winpairs](../gauntlet/results/winpairs-2026-12-22.md)) |
| 2, a text given to a host | **Done** ([textrow](../gauntlet/results/textrow-2026-12-22.md)) |
| 3, a table by a rule with an `if` | not begun |
| 4, a program over 250 lines | not begun: 79 programs and the largest is still 209 lines |
| 5, the five slow tests | not begun |
| found on the way | **six wrong answers**, five of them in main ([wrong-answers](wrong-answers.md)) |

## 2. What this round established

- **Programs find what analysis tests do not, and declarations are programs.** Every wrong answer came from a package's own shape: an object that changes read by pure calls, two made alike, a table that is the object's memory. The corpus had 7,600 lines and few such objects.
- **Four of the six are one mistake: a sentence true of a value said of a thing that changes.** Pure calls came to read objects ([ADR 0256](decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)), and each reader of "pure" that had meant "always the same" was wrong from then: names, windows, equality of what is made, laws. They were found one at a time, over a day, where
  the change of a word's meaning called for asking every reader of it at once. The other two are a declaration that said less than Go does (two appends, each over the other) and a constant nobody had read (`go 1.21` in a program's `go.mod`).
- **An older rule asked what it is for** found a hole in the newer one, and was deleted.
- **What is quadratic is seen at three times the size**, not before.

## 3. The measures

- **The balance**, `python gauntlet/balance.py aa4f559b HEAD`: **22.1 → 13.9 : 1**. The language's programs 7,641 to 12,258 lines, the compiler 169,203 to 169,864.
- **Proofs**: 8,432 of 8,434 operations, 1,765 of 1,812 loops, of 961 emitted programs. The 13 loops more that are not proven are the new programs'.
- **Compile time**: `hello` on Go 400 ms, against 240. Reading the library is most of it.
- **Emitted text**: one program's, its machine code the same.

## 4. Process

- **Eight branches met in the declarations two packages share**, and in no worker's test: thirteen programs were refused only once joined, and one conflict was settled for the older side, a wrong answer fixed that morning. A check of a class held it. What a merge settles by hand is run through the checks of its class first.
- **A list kept by hand was a third of the truth**: coverage named 89 packages of 161, the templates' check nineteen. Both read the files now.
- **A test's `grep` hid its own failure to build, twice**, and an old profile was read for a new one.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **Every reader of `pure`**, listed and asked whether it means "does nothing" or "always the same": §2's second point, as a table with a test for each row.
2. **A join, a table and a loop of two host types** is of the smallest set both lie in, not of the first's.
3. **A compile reads the modules its program names**, and the imports a template needs are derived from it.
4. **A function the host keeps beyond the call**: a research document, and hamza's decision. It is the wall most packages share, and an interface a program implements is the same closure with a receiver.
5. **A table made by a rule with an `if`**, copied by another rule, known equal to it.
6. **A program over 250 lines on Go's packages.**
7. **The five slow tests that share a process's state**, and the bugs left ([stdmerge](../gauntlet/results/stdmerge-2026-12-22.md)).
8. **The book's findings** as they come.

**Deliberately not next**: the list of CLAUDE.md's plan; and the packages not begun, reflect and encoding/gob among them, until a program asks.

## 6. For hamza

1. **The push of main.**
2. **Three pairs of Win32 that do not fit** the formulas, and **the console that opens with a window**.
3. **A type whose objects never change**, and **an accessor that gives the same object each time**: a sentence for each, or none.
4. **A channel's wait as a call that blocks**: `<-ctx.Done()` could be declared today, or waits for [ADR 0081](decisions/0081-concurrency-is-typed-processes.md).
5. **A quiet machine for `check -timing`.**
