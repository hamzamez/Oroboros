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

**And two that the first mend brought**, found by comparing the text of the 954 compiles and by three tests:

- A function that is lent a table and only hands it on, in a loop, stores nothing itself, so its loop's table was still a frozen one, and an owner was counted for it: `union.find`, 16 statements, was 462 lines of LLVM. What a header says is lent is a buffer before the first statement is read (`PlantLentUnseeded`).
- A table of numbers was known by the word `array` that begins its type, so one typed `buffer` was taken for a part of what it was read from, and a file's bytes could not be read once the file was closed (`PlantWrittenTableIsAPart`). `ReadFile` was written out at its calls again, in every program of Windows that reads a file.

**The message of a false invariant says which values are of which moment** (the book session's B139). *false at: n = 7, s = 21, i = 6* named the `s` that `again` was given beside the `i` of the round before, and no run has the three together. It says *s = 21, after the round where i = 6* (`PlantMomentsMixed`).

**The judge of the text** (`ir/judge`) reads past a table's reading to an assumption of it, and asks of the relations only the end of a range that the statement does not give.

## Paid and bought

Compile time of raylib's programs for Windows, as its repository was at 4e77c00, nothing kept, seconds of the clock, six at a time:

| | before the batch | now | opened, before and now |
|---|---|---|---|
| the 109 programs | 444 | 450 | |
| Accretion | 61.7 | **46.1** | 1, 3 |
| Roundelay | **33.8** | 51.6 | 2, 3 |
| `tests/space.oro` | 8.4 | 10.8 | 4, 16 |
| Foundry's test | 3.8 | 5.6 | 0, 0 |
| Ouroboros' test | 2.0 | 3.3 | 0, 2 |

Alone on the machine, main at 2e91fd652 took 96 s for Roundelay where the compiler before the batch took 20 to 22 and this 30, by turns. The fault that wall 67 reports is mended; what is left of it is below.

- **Programs**: all 954 compiles of the corpus (Go and Windows) answer and refuse as before, with bodies apart as a large program has them and by the ordinary rule. The code of 56 of the check's 1,544 emitted texts differs: Go 7,818 bytes less in all, Windows 100,144 less, the browser 191 more. `files/copy` on Windows is 10% shorter; `containers/network` 19% longer, whose union's functions now stand once each, called, where they were written out.
- **Run time**: `wc`, `crc32` and `count` on 120 MB and on 3 KB are as they were, within a run's difference.
- **Proofs**: 33,374 of 33,376 operations and 11,277 of 11,470 loops, 162 and 96 fewer of each, since what stands once is proven once. The same two and the same 193 are left.
- **Ranges the text gives no reason for**: 10,299 → 10,244.
- **Compiler**: 413 lines more and 17 less, 179 of them `ir/putfold.go`. Nine planted faults, each seen to show.
- **Language, refusals**: none changed; the words of one message.

## What is left

- **Roundelay takes 1.5 times what it did before the batch**, by one claim, `mx - menu[5]` of its pause menu. The menu is a table of eleven numbers said to be ±2²⁴, and only its sixth place is small, which is known while the two functions that write the menu are written out. The claim is searched for twice, by the nearest loops and then by all, before the two are opened. It is the compiler's: a small table's constant places are to be known apart across a call, as they are within a function. A record with a field for each place has a set for each, and should not need it (not tried).
- **How this was missed.** The round before the merge compiled raylib's programs and compared only whether each was taken. It now takes their repository as it is that day, and compares the time, the bodies opened, and the faults the compiler says of itself, and builds the games' tests on Go. Its first two timings of today were no measurements: the shell's count of processor time is blind to a Windows program it starts, and the copy timed next was a week old, in which Roundelay has no pause menu and is as fast as it was.
- **The header's word on a table is read in several ways still**, which is the next step ([born](born-2027-01-02.md)).
