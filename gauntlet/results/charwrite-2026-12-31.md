# charwrite: a character written at the end of a text costs its bytes (2026-12-31)

[fourtimes](fourtimes-2026-12-31.md) left `utf16` on Windows at 1.33 times C by hand, not profiled. By its steps (10,000 characters, 4,000 times, the least of 9): the units of a text 93 ms and C's 127; those and the bytes, 104 and 91; the units and **the text again, 411 and 235**.

## What it was

**1. The text of each character was still made.** `s ++ string_of(c)` writes c's bytes after s (`concat-char!`, [ADR 0295](../../docs/decisions/0295-a-text-that-grows-is-written-in-place.md)), and the call that had made c's text stood there still, read by nothing: a region of 64 bytes taken, the bytes
written and checked to be UTF-8, the region given back, at each character. A pass before this one takes away what nothing reads, and none comes after it. On Go the printer writes no such value, so nothing showed.
Now what makes a text whose parts are written goes with its one reader (`ir/growtext.go`): the pass knows which that is. 409 ms to 281.

**2. The rare case stood beside the common one.** Where the text has no room it is moved to a region of twice the length. That was in the function that writes, which so saved seven registers at every character. A region's length doubles, so of n writes about log n move it: a call costs them nothing.
The move is a function of its own, `text-move`, and LLVM is told that it is rarely run (`cold noinline`). 281 ms to 263, and C by hand 258.

**What it was not: the length kept in memory.** In C, the same loop with the length read and written in the text's own first word takes 282 ms, and with it in a register 329 and 257 by how the room is asked. So a growing text needs no other representation.

## Paid and bought

| | |
|---|---|
| run time, Windows, the least of 13 | `utf16` 0.76 of what it was, 0.99 of C by hand; `format` 0.92; `split` 0.96. The other 19 programs of the library's harness are the same bytes |
| code size | 39 of 489 examples change: their objects 1.2% larger together, 12 smaller and 25 larger, `logic/cards` by 19%, since what is left of the write is small enough for LLVM to write it out |
| emitted text | the same 39, 1.0% fewer lines, and on windows32 38. On Go 7, by the numbers of their variables alone |
| proofs | a program that made such texts counts one loop fewer, the check that a character's bytes are UTF-8 |
| refusals, language | none |
| compile time | not timed |
| compiler | 45 lines; one word a target may state, `text-move` |
| made less general | a term of a target's that calls another held it whole; one that moves a text is called |
| faults | `PlantWrittenTextMade`, `PlantTextMovedWithin`, `PlantGrowthBesideWrite` (`TestACharacterIsWrittenAtTheEnd`), and the move that gives nothing back (`TestAGrowingTextHasRoom`) |

## Tried and left

- The same words on a map's growth: a map of 20 or 1,000 keys 0.98, the gauntlet's word count and its tally 1.02 in each of three runs. No gain, so not said.

## Not built

- The write itself written out at each place it is called: by hand 213 ms and not 263. LLVM decides that by size.
