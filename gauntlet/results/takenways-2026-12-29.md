# A walk of who gives up what has so many ways and no more

2026-12-29. `oro run -target=windows` of a game of 1,260 lines (raylib's Roundelay) held 25.7 GB and the machine with it. The `oro` was of 2026-12-27; the compiler of 2026-12-29 did not.

**The cause.** That what is opened, lent or locked is given up on every path is decided by a walk of the paths (`ir/taken.go`), and a state of it is what is known at a place: k truths are 2^k states. Each was kept as its text, so the heap was 75% those texts. Since 2026-12-28 a first walk forgets most truths and answers most programs; where it refuses, the whole walk followed, and had no end but the machine's.

**What is done.**
- A state is kept as a digest of 16 bytes.
- A walk has 2^18 states at the most. Past that the program is refused, by what the first walk says where it said something: the first walk's refusal may be of a program that is right, and never the reverse.
- The struct cells of a function are found once a pass, and not by a walk of the function at every read of a field: 12.3 s of 86.7 in the profile with `ORO_CLOSED=0`.
- A run against a made-up host takes its choices from the light source of random numbers the claims' runs had: 3.4 s of 90.9.

**Roundelay for windows**, the machine in use, capped at 6 GB:

| compiler | |
|---|---|
| of 2026-12-27, bodies apart or not | stopped at 6 GB after 159 s and 150 s |
| main, 3c68627a6 | built, 111 s |
| the batch, before this | built, 87 s |
| this, beside nothing heavy | 43 s; with `ORO_CLOSED=0` 32 s, where the one before took 37 |

The first three ran side by side and beside a sweep, so their seconds are not to be compared with the last row's.

## The judge was wrong of a text joined

A structure's cells are found once now, and what a host answers a run is drawn otherwise. The check then said of `examples/win/typed.oro` that its call of Windows was given a text with a zero in it. The program was right:
it asks `nulfree(s)` and gives `s ++ "\n"`. The judge drew an answer for each text apart, so the joined one could have a zero that neither part has. No word has one where no part does (ADR 0091: ν of a join is the join
of ν's), and the judge answers of a joined text by its parts now (`ir/hostrun.go`, `ofJoined`; `TestARunGoesIntoABody`, its fault `PlantJoinedTextUnread`).

And a target's set declared twice alike in one file was refused, where in two files it is one, as glue has it. Twice alike it is one in both now, and otherwise the refusal says both.

## Paid and bought

| | |
|---|---|
| compiler | about 60 lines |
| refusals | a program whose first walk refuses and whose whole one has more than 2^18 states |
| emitted text | none changed by the digest and the limit; the corpus's by the check |
| witness | `TestAWalkOfTooManyWaysIsStopped`, its fault the walk without a limit |
| owed | compile times on a quiet machine; why bodies apart cost small games more than they save (Comet: 18 s against 12, both beside a sweep, from an empty store) |
