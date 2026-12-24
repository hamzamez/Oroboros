# Assessment: Go's library to 98%, the browser's whole API, and claims about doubles that were read as integers (2026-12-24)

127 commits since [assessment-2026-12-23b](assessment-2026-12-23b.md). It is late by the rule of 30 commits: the workers' branches made most of them in one night. The full check passed on `13dad333`.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, what a message holds | **Done** (ADR 0271, 0272, 0273) but for a set that names itself through an address, built on the next batch |
| 2, three programs on paper | **Done**, with `receive`, `start`, `send` and `watch` alone |
| 3, what is not known, measured by hand | the programs are written, on the next batch; not timed: every quiet hour had a check in it |
| 4, the pass on the IR | what it means ([processes](spec/processes.md)) is here; its derivation, its reader and an interpreter of it are on the next batch |
| 5, 6: the supervisor, Go's own | not begun |
| 7, target declarations read as trees | the host declarations are, here; the forms, on the next batch |
| 8, the hosts whole, by workers | **Go 9,289 of 9,433 names; the browser's API done** at the standards' own files, each claim a person made shown by Chrome; Windows on the next batch |

## 2. What this round established

- **A host's double is not the language's.** F64 is a set of rationals; a host's holds NaN and the infinities, on which `x == x` is false. They were one set, so what F64 promises was believed of a host's answer, for claims, equality and tables. They are two now, and crossing is an operation that can be refused.
- **A claim about doubles had been decided as one about integers.** `x < 1` gave `x <= 0`. It is decided on the grid of doubles.
- **The browser's library found what Go's did not**, since a page keeps its functions and Chrome says at once what a declaration gets wrong: a method that answers nothing had been given its object; a table finished and given at `Any` was written by the call.
- **Every wrong answer of this round had one of two causes**: a set asked of no one, or two sets taken for one. Both are the last assessment's. The mends are now at the one place where a value meets a set.

## 3. The measures

- **The balance**, `python gauntlet/balance.py 084cbee7 HEAD`: **12.1 → 9.9 : 1**. The compiler 179,499 to 180,425 lines, the language's programs 14,826 to 18,274. The declarations of hosts 32,502 to 57,475 lines, counted in neither.
- **Proofs**: 9,507 of 9,509 operations and 1,939 of 2,007 loops, of 1,060 emitted programs, from 8,854 of 8,856 and 1,833 of 1,893.
- **Emitted text**: 245 runs changed or new, accepted.
- **Compile time**: not judged. A target of 57,000 lines costs each compile its load, which the next batch reads by declaration.

## 4. Process

- **The full check failed three times before it passed**, each time on a handful of tests, and each time it continued from where it was. A failure cost minutes of work and an hour of the clock.
- **A test that counts work asked a store what a run before had left there.** It passed alone and failed in company. Such a test now asks no store.
- **One assumption of the next batch is already known to have been wrong**, and was found by a test written for another thing: a target loaded in part had no `ReleaseDC` for the program that forgets to call it, so forgetting it was accepted. *What is asked of everything a target has must be answered of everything it has.* It never reached main.

## 5. The next plan

The one in force: the unknowns timed, the pass on the IR in the order its derivation gives, on the next batch, the supervisor, Go's own. The next batch goes in first. **Deliberately not next**: CLAUDE.md's list.

## 6. For hamza

1. **The push of main.**
2. [processes.md](spec/processes.md) §8's four questions: when a program ends, what may be started, an address nobody may send to, a message no arm takes.
3. The eight decisions set aside with their examples, first among them methods a host calls on a program's own value.
