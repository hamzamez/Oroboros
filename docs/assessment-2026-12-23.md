# Assessment: a large program's compile, what a call may do, and what a table holds (2026-12-23)

Taken as the plan of [assessment-2026-12-22b](assessment-2026-12-22b.md) ends: 114 commits since it was written, 47 results, eight decisions. Main has the first eighty or so; the rest is branch `next`, which waits for one check from scratch and hamza's word.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, every reader of `pure`; a type whose objects never change | **Done**: two more wrong answers of what a pure call reads ([ruleobject](../gauntlet/results/ruleobject-2026-12-22.md)); the type is left for concurrency, one program of 42 differing by it ([persistent](../gauntlet/results/persistent-2026-12-22.md)) |
| 2, a large program's compile | **Done**: a real tool of 2,709 lines in 18 to 20 s and 800 MB, where it took 31 s and 2 GB ([ownkit](../gauntlet/results/ownkit-2026-12-23.md), [carried](../gauntlet/results/carried-2026-12-23.md)) |
| 3, a compile reads what its program names | **Done** ([ADR 0263](decisions/0263-a-compile-loads-what-its-program-mentions.md)): `hello` on Go 420 to 265 ms |
| 4, a window opens no console; a channel's wait is a call | **Done** (ADR 0264, 0265) |
| 5, two host types in one place | **Done** (ADR 0266) |
| 6, a function the host keeps | **Done on Go** (ADR 0267): a web server with a shared counter, and `oro check` saying where order can matter |
| 7, a table by a rule with an `if` | **Done** ([fillrule](../gauntlet/results/fillrule-2026-12-22.md)) |
| 8, a program over 250 lines | **Done**: `weblog`, 307 lines on 25 modules, whose compile did not end the first time |
| 9, the slow tests, stdmerge's bugs | **Done** but `atomic.Pointer[T]`, left for a program ([sideby](../gauntlet/results/sideby-2026-12-23.md)) |
| 10, the book's findings | **Done** to 349; its chapters say each refusal's line |
| not on the plan | the words that go (ADR 0268), effects as footprints (ADR 0269), concurrency's meaning and surface (ADR 0270), and **seven wrong answers** |

## 2. What this round established

- **A claim owed and asked of no one is the commonest cause of a wrong answer**, and the last three were of one kind: what a table or a map *holds*. A map's values at a call, a table's elements in a parameter, a buffer made of `0` that held texts. Each was found by accident, the last while copying a message for the book. Every place a value of one set can stand where another is claimed is to be asked of a
  machine, and nothing does: the random searches write programs whose sorts are right.
- **A proof is of a definition, not of a copy**, and that is what made large programs compile. What was slow was the same question asked again: of each copy, of each analysis, of each loop's body.
- **A thing that is a pair of simpler things needs no rule of its own.** A choice of parts of tables was refused, then copied; written as a table and two ends, three laws gave it, and a rule built first for the ends' order was removed, no program needing it.
- **An older program's own question is the best test.** The brother's tool, the book's lock loop and `weblog` each stopped the compiler where its own corpus had not.

## 3. The measures

- **The balance**, `python gauntlet/balance.py ef9045e9 next`: **13.9 → 13.9 : 1**. The compiler 169,851 to 177,377 lines, the language's programs 12,258 to 12,760. Level, and not falling: 7,500 lines of compiler for 500 of programs.
- **Proofs**: 8,658 of 8,660 operations and 1,793 of 1,842 loops, of 971 emitted programs. The numbers rose with the case `parts`.
- **Emitted text** since main: 9 runs of 1,564 changed, the lexicographic order and `uses` shorter, the rest renamed or a `0 +` gone.
- **The check**: from scratch, 24 to 30 minutes. With its tests side by side and a failed run continued, not yet measured whole; the merge's is the first.

## 4. Process

- **The check was run again from nothing each time one test failed**, 40 minutes a time, until hamza asked what it was for. It is one rule now: every test passes once on what it reads, and a failed run is continued ([resume](../gauntlet/results/resume-2026-12-23.md)).
- **Two tests had pinned a wrong answer**: one asked that a table of `0` be read as a `Bool`. A test that says what the compiler does is not one that says what it should.
- **A list written from memory had two things never built** in it, in a note to the book. Each line of such a note is asked of the compiler first; this one was, and lost them.
- **This assessment is late**: due at 30 commits, taken at 114.

## 5. The next plan: concurrency

By dependence, a wrong answer first (none known):

1. **A search for a value of the wrong set.** A program that compiles, one expression of it replaced by one of another set: it is refused, or it answers as its meaning says. The cause that let through the most wrong answers has no search of its own.
2. **What a message holds** (ADR 0270's first consequences, each of use without processes): a constructor that carries several values; one that carries a table; a set that names itself through an address.
3. **Three programs on paper**, before the pass: a chat, a supervised pipeline, an overloaded server. What they cannot say comes to hamza.
4. **What is not known, measured by hand**, on a quiet machine: a message between threads, a crash's catch, a count at back edges, code size, a server whose steps do work, against Go, Erlang and Tokio.
5. **The pass on the IR**, once for every target: `start`, `send`, `receive` (ADR 0081's item 5).
6. **The supervisor**, the clock and `call`, in the library.
7. **Go's own**: `go f()`, channels, `select`, in Go's layer; it rests on ADR 0267, not on 2 to 6.
8. **The book's findings** as they come, and what is owed: every refusal of a program printed at once, and a loop not proven to end named by its line.

**Deliberately not next**: the list of CLAUDE.md's plan; `atomic.Pointer[T]` and the packages not begun, until a program asks; processes on another machine; a count for a table two processes read, until a program is slow by its copy.

## 6. For hamza

1. **The merge of `next`**, and when its one check may take the machine.
2. **The push of main**, ready now at 18edf26f. TinyRetroPad's tutorial waits until main has `next`.
3. **`0` no longer makes a table of truth values or of pairs**: `false` and `(0, 0)` do. It closes a wrong answer, and a program that wrote `0` for its flags is refused with that advice.
