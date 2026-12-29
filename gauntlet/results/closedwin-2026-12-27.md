# A definition's body is compiled once in a large program, on Windows too

2026-12-27. [modular-research](../../docs/modular-research.md) §4, items 2 to 4, after [closed](closed-2026-12-27.md), which built it on Go and in the browser and left Windows: `who` took 21.6 s factored and 37.7 s closed, 12 of its bodies opened.

An entry of 300 statements or more is now compiled so on every target. A smaller one, or one whose bodies are mostly called once, is factored by shape on Windows as it was (ADR 0214).

## Why its bodies were opened

Windows holds more of a program in tables than the others do, the lengths of texts among them, and each cause was one word used for two things.

- **A length no run has reached was "any length".** The sets of a body's parameters are found from below, and what has not been reached yet is nothing, the bottom. It was written as every length, the top, so a body was asked to stand for all of them. It is *none* now.
- **What a caller is decided to give can be less than what it was staged to give.** The body is asked again of the larger set, where that is a set of the word, before it is opened.
- **An integer past the words is held in a table of digits there**, and the inference read it as a table: `sales` ended in "a compiler bug: x-int-root is given 0 in array int". A number is one however it is held.
- **The length of a part of known length, and the bytes of a constant text, were not said** to the body they were given to.
- **An attempt given up took the target's own helpers with it**, and the program, compiled the old way, was refused: "term.lang.release is not a primitive". It takes back its bodies alone.

- **A body was refused an address**, by the rule for an entry point, whose caller is outside and could give an address of anything. A body's callers are the program's own code. Every text Windows leaves at an address was read by code of its own at each call: over the 17 programs that do, 26 bodies were opened and now 1 is, and the text of 14 is shorter, `spelled` 1,764 lines to 1,455 and `whereis` 3,307 to 2,630.

`who`, `devices`, `folders`, `uuid`, `spelled`, `mirror`, `entries`, `catalog` and `sales` stand by these.

## Measured

143 programs that compile for Windows, on a machine in use. No verdict differs. 27 of 129 compiled both ways fall back, most for having little apart; the attempt costs each 0.1 to 2 s.

The 102 whose bodies stand, before the last of these:

| | factored | once |
|---|---|---|
| our compile, each pair one after the other | 457 s | 275 s |
| lines of LLVM | 615,004 | 567,297 |

The text grows for some: `network` 1,653 lines to 3,180, `acl` 801 to 1,136, `du` 9,863 to 11,481. Opened bodies are the usual cause, and the main reason one is opened now is a handle: a body that answers a handle, or takes one to its end, does not say so in its inferred header.

`events` hung once in the sweep, no work done in 200 s, and took 1 to 3 s in every other run. It is the stall seen before and not explained.

## What failed first

- Two relations added to the search, for `who`, changed nothing, and were taken out. The cause was the length above.
- Asked again of the larger set, a body was given an integer past a word, which no body may hold (`TestABodyIsGivenNoNumberOfNoGrid`). Only sets of the word are asked again.

## What the full check found

Four faults of this step, found by the check of the batch and by nothing before it, and none in main:

- **A `where` that did not follow was believed.** Where a claim of a body is refused, the body's others are known from then on to hold. The one refused was looked for by where it lay in memory, and the pass that chooses how a number with places is held writes every claim of the function again: it was not found, and was taken with the others. The book's `no-places` and `no-end`, refused since they were written, compiled. A claim now says which of the text's it is (`ir.OfText`), and where a pass's own claim fails nothing is believed. `TestAClaimWrittenAgainIsOwed`.
- **A text that grew in a function and was answered was given back by nobody.** Whether a function makes what it answers was asked of its finished text, where a text begun in a region of the heap is the allocator's own calls and no birth to be seen. 400 texts of 60,000 letters stayed until the program ended, 36 MB where it had been 9. It is asked where the function's own releases are placed: 8.5 MB. Nine programs of the corpus give back more than they did. `TestAGrownTextAnsweredIsGivenBack`.
- **A slot no tag selects was given back to the heap.** A body that answers `'none` answers the zero table with it, which lies in the program's image, and its caller gave it back as made there: `ls`, `du` and `next/rules` ended in 0xc0000374. It is given back by the release that asks whose a table is, `release-text`, and W11 refuses the other (`TestAnAnsweredZeroIsNobodys`). The 142 Windows programs had been compiled and compared, and 7 of them run against hosts made up: no judge read the end of a slot. The run with storage (`ir/heaprun_test.go`) reads it now, of programs compiled whole; of bodies apart it is owed.
- **A text answered in one arm was kept for what the other answers.** `'none` in one arm and a text made in the other: the zero's text is nobody's, and the function was taken to make no text. A million texts of `StrDupA` stayed, 185 MB. A literal in an arm is what it is at a join, the unit of who owns. `TestATextAnsweredInAnArmIsGivenBack` calls a function of each of seven such forms thirty thousand times.

No case of the differential suite has 300 statements, so none had been compiled so. With `ORO_CLOSED=1` its 131 cases answer alike on Go and Windows, after these.

Four tests asked for the whole form without saying so (`TestAClaimInsideTheWordIsKeptByTheRung`, `TestAClaimIsAFactBesideZ`, `TestAFileReadIsReleasedByItsOwnLayout`, `TestATableHandedOnIsReadAtOneWidth`), and two faults were given smaller programs to be seen by: what the verifier refuses of a body apart is compiled another way, and nobody is told. One line of the book's chapter 25 names a value by another number.

## Paid and bought

| | |
|---|---|
| bought | 182 s of 457 s of compile time over 102 programs; 8% of their text |
| compile time | 0.1 to 2 s more for the 27 that fall back |
| run time, size of the programs | owed, on a quiet machine |
| proofs, refusals | no verdict changed over 143 programs |
| the compiler | the factoring stays for what is small or falls back, so nothing is paid back yet |

## Not built

- ~~Who owns a handle a body answers or takes, inferred as its sets are: some 24 openings in the sweep.~~ **built** ([bodyowner](bodyowner-2026-12-27.md), [handleowner](handleowner-2026-12-29.md)).
- `win/squeeze` and `win/web` open every body for one refusal that names none: a text is made in a table whose elements have no range yet, asked at 8 bytes an element and given back at 1 (W11, the check that frees what was asked for). What is emitted then is right.
- The factoring taken out: first what a small program does without it.
