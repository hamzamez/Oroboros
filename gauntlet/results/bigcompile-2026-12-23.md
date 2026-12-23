# A large program's compile: five passes that asked again what does not change, and a fact told 256 times: 2026-12-23

The plan's item 2, after [2026-12-22's](bigcompile-2026-12-22.md), and its item 6. No program of the corpus is large, so its programs were made so: `main`'s body run 1, 8 and 32 times (178 programs on Go), and each whose time grew faster than its text was profiled.

## The passes

Each asked, once a loop, a window or a pair, a question whose answer is the function's text and no fact of the round. The answer is found once and kept.

| pass | what it asked again | now |
|---|---|---|
| `ir/restrict.go` | every definition of the function, at each loop | the operands of that loop's guards |
| `ir/window.go` | which windows share an owner, over all of them, at each window; every call, at each use | the connected components once; the calls that may end a window once |
| `ir/epoch.go` | which statements write a region, by walking it, at each call | a sorted list a region, searched |
| `ir/plan/plan.go` | which tables are frozen, at each loop | once a function; nothing where no loop variable is a table |
| `ir/trip.go`, `ir/sct.go` | what every guard above a back edge says, at each pair of the loop's variables | the guards that name a value, once a value |
| `ir/bodymemo.go` | a copy of every value's consuming call, at each loop's evaluation | none: it never changes |

| program, repeated 32 times | before | after |
|---|---:|---:|
| `d12`, 12 layers that each call the one below twice | 49.8 s | 10.9 s |
| `uses` | 39.3 s | 13.3 s |
| `mkcert` | 23.5 s | 4.1 s |
| `exe` | 18.3 s | 3.8 s |
| `etag` | 5.6 s | 3.8 s |

"Before" is the branch as it was, or with the first pass alone mended (`uses`, `mkcert`). One run each, beside the night's check: the direction and the size are the claim. No compile of a program as it stands was timed; `check -timing` is owed.

## The compile that did not end

[weblog](weblog-2026-12-22.md)'s `request`, 70 lines, did not end in nine minutes with its result claimed. It was **one question of 52 facts, one of them half a million characters long and there four times**. What a choice ended with is one formula over all its results, and was told once for each: a record of four, of a choice whose arms end with choices of four, four deep, was the inmost told 4⁴ = 256 times. The search's budget counts its branchings, and it was the reading of the facts between two of them that did not end.

What is known at a point is a set (`ir/known`), and a set holds a thing once: a fact told again where it was told adds nothing. **`request` compiles in 3.4 s.** `TestAFactToldAgainIsKnownOnce`.

`weblog`, 307 lines, now ends in 30 s, and is refused, for a reason that is real: `sort.by(…, order.compare_strings)`. Nothing says that the comparison of strings is an order, which [ADR 0187](../../docs/decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md) left owed until the logic proved it of tables, as it has since (ADR 0231). No program could sort its strings, until [strorder](strorder-2026-12-23.md), the same day.

## What is still beyond line: the case for a function decided once

- **A claim's facts grow with the program before it.** `cards` run 20 times: each claim is given 35 facts of every earlier run, all of them about results made from the one table that each run reads. Past 400 facts no more are taken, so from the 14th run a claim is without its own, stays open, and the search of invariants takes 27 claims, 1,882 terms and 74 loops together: 6 s at 16 runs, over 60 s at 20.
- **A proof can be lost by what stands beside it.** `jget` run three times is refused, 12 of 72 operations, where once it is proven. Which limit it passes was not looked for.
- Each definition's body is staged, decided and printed once a call, and grows in line: `freq` 8.7 s once, 60.8 s eight times.

A definition decided under its own header has none of its caller's facts, and gives its caller none but its promise. That is [modular-research](../../docs/modular-research.md)'s, and these are what its measure is to move.

## A test that asked a clock

`TestAProgramsLimitIsItsRun` failed the night's check of 2026-12-22: it gave a new process 300 ms to start and to end, on a loaded machine. What it claims is an order, that a program's limit begins after its build, and it asks that now, with no clock.

## Witnesses

The emitted text, the notes and the refusals the same, before the passes and after, and before the set and after: 388 programs on Go, windows and the browser each time. The tests of windows, epochs, termination, restriction and reuse, with their planted faults.

## Paid and bought

- **Bought**: the two tables above, and a program that did not compile.
- **Compiler**: 260 lines more. **Language, emitted text, refusals**: none.
- **Owed**: `check -timing`; the search's budget, which counts branchings and not work, so another formula could take as long; `jget`'s limit; the two rows above that wait for item 2's decision.
