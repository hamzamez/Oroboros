# What a function compiled once is told of a table it is lent (2027-01-02)

Raylib's walls 66, 67 and 68, of main `2e5a8efb0`, found by that session an hour after the merge: a right program that Go refused to build, a game that took 3.4 times as long to compile, and a fault of the compiler's own, said by itself three times. All three are of [ADR 0336](../../docs/decisions/0336-a-body-answers-what-it-leaves.md): a definition that is lent a table is compiled once since that batch, where it was written out at each call.

## What was wrong

A definition compiled once knows of a table what it is told. Six things were not told, or not asked well.

1. **The header's set, at the join of what is given and what is left.** The sets of a body are found by rounds, widened where they go on growing, and met with the header's each time. A table that is lent is in one storage before and after, so the two sets were joined, and this join was not met with the header's. `t[1] := (a + 1) mod 100` of an `Array(0..99) inout` went 0..2, 0..3, 0..4, 0..5 and then every number of a word.
2. **The header's set of a table of rows.** An `Array(Lamp)` is held as a table for each field, and nothing was said of any of them.
3. **The length of a lent table.** The lengths of a body's tables are told to it, to those typed `array`. One that is lent is typed `buffer`, and was told nothing. Where a table of rows was lent, only its first column kept its length, by the header's `where len(t) == 3`.
4. **Which bodies to open.** A claim that fails opens the functions its values are made of. For `mx - menu[5]` that was everything `menu` was ever made from, thirteen functions, where two write the menu. Now the nearest are asked first, those whose answer the claim reads with no other call between, and a store at another constant place is no part of it. The same for the relations that are sought before a body is opened: each of those was a proof of `main` again.
5. **That a table handed back is still a buffer.** What a call answers was typed by what the callee says, an `array`, also where it is the caller's own buffer coming back. A block that stores into it next, made a function of its own, then stored into a frozen table, and the way of compiling was given up (W7).
6. **The constants of a call, where a body is put back.** Staging a definition at a call with 0 chooses the arm of `if k > 0`. Putting the body's text back did not, and left `if 0 > 0 { t[0 - 1] }`, which Go refuses whether or not it runs.

(1) to (3) are the fault the [assessment](../../docs/assessment-2027-01-02.md) names in §3 once more: a set or a length is said where a table is given, and not where it is lent, or is of rows.

## What was done

`hullsOf` meets the join with the header's (`PlantLentJoinUnbounded`); `saidOf` says of each column its part's set (`PlantRowsSetUnsaid`); `KnowLens` tells a buffer's length, which no store changes (`PlantLentLengthUntold`); `behind` answers the nearest too, by place, and `blame` begins with them (`PlantAllBehindAtOnce`); a table that a function of the program was lent and hands back is typed a buffer of the set it says (`PlantHandedBackFrozen`); and a body put back is folded by the constants it is given (`ir/putfold.go`, `PlantPutUnfolded`). The tests are in `cmd/build/lentwalls_test.go`, six small programs, each seen to fail with its fault on.

## Paid and bought

TABLE

- **Programs**: the 954 compiles of the corpus answer and refuse as before; the code of CHANGED differs.
- **Compiler**: about 330 lines more, 190 of them `ir/putfold.go`, half of that comments and its tables of operations.
- **Language, refusals**: none changed.

## What is left

- **Roundelay is still slower than before the batch.** One claim, `mx - menu[5]`, is searched for twice before the two functions that write the menu are opened: first by the nearest loops, then by all. It is the compiler's. What would avoid it is to know a small table's constant places apart across a call, as they are within a function. A record with a field for each would have been proven at once.
- **How this was missed.** The round before the merge compiled raylib's programs and compared only whether each was taken. It now compares the time, the bodies opened, and the faults the compiler says of itself, and the rules of the games are built on Go.
