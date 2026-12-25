# A table of texts in a message is given back (2026-12-25)

[ownership-research](../../docs/ownership-research.md), "A table of texts sent to a process". On windows a message held such a table for good, words and all. Whoever has it last now ends each word and then the table, as for a text and a table of numbers ([shares](shares-2026-12-25.md)).

## What it does

One fact makes the receiver's end right, and the receiver cannot see it: **every word of a table in a message is that table's**. So it is made true where the table is sent.

- A word moved in is the table's. One that is another's too is given a share where it is put, and one moved about in the table a share at each move.
- Where whose the words are is not known, a table of its own is sent, `array { t[k] : k ∈ 0..len(t) - 1 }`, each word with a share. W11 refuses a table sent otherwise.
- The end asks the count of the table alone, `shares.alone(p)`; the last ends the words, and then the storage. The scheduler does the same for a message that reaches nobody.
- A receiver whose words may have left the table by a way it cannot see keeps the table.

## Measured

A thousand rounds of each, on windows, the process's heap before and after. Go gives the same answers.

| | before | after |
|---|---|---|
| sent and read | 288,000 bytes lost | none |
| one table to two processes, and read after | 576,000 | none |
| one whose words were moved about in it | 288,000 | none |
| one of a caller's words | 256,000 | none |
| a word kept past its table | 288,000 | none |
| to a process that ended | 288,320 | none |
| begun with one, and one a crash held | 584,832 | none |
| of literals | 64,064 | none |

Three are still lost, and the test says so: a receiver's table joined with one of a map's keys; one chosen between a table made each round and one made before the loop (42,944); and words whose bytes a kept function reads (128,256), which are lost with no message too, and in main.

## What failed first

- **A wrong answer in main, on windows.** The keys of a map, sorted in place, lost their shares. A word read in an arm of a choice, `x = if i < n { t[i] } else { "" }`, was not seen to be used after the store that ends it, since the question was asked in the arm. For integers past the word the same function answers whether a copy is needed: `809071683` for `220849316`, and for texts `395793227` for `308210052`. It is asked now of each name the read goes by (`outlives`, `onward`). My first mend, to leave such a table out, hid it, and is gone.
- **A program refused.** `loop last = "" { …; again(t[1]) }`, t a table of the round, was refused by W11 on windows, with no message in it: the word outlives the table that lends it. Such a join is given a share.
- **A clone that shared.** `cloneRegion` left a statement's storage the clone's and the original's, so a rule printed as two loops ([concat](concat-2026-12-25.md)), each part of which makes a table, was text LLVM refuses. It was in the batch and not in main; a full check ran beside and had not met it. The witness is a program of eight lines, and `TestACloneSharesNothing` asks every list of names a statement or a region has.
- `(zero)`, what stands in a message for a table its constructor has not, was read as filled by who we do not know, and a copy of it was sent each time.

## What the check met beside it

The full check that ran on the batch failed three tests, and none of them for this.

- **A test that had been stopped was counted as failed** (`TestAStoppedGroupGoesOn`). A group stopped for memory is killed with all under it, and where test2json outlives the test's program it ends the test that was running as "fail". A commit was refused for it by chance of timing. A failure is now one that says so, and the rest is run again (`dropKilled`).
- **The run with storage did not know a text that grows**, so nothing asked whether one is ended twice or never. It knows the three operations, and faults where a version is read after a later one or written while another has it.
- **`caret-win` is larger**, by the copies of [concat](concat-2026-12-25.md); its bound says so.

And a random program was refused that is right, on main as well: `(0 - 2 * b) % ((b % (i*i + 3)) * (b % (i*i + 3)) + 3)`. It is in [not-built](../../docs/decisions/not-built.md).

## Paid and bought

| | |
|---|---|
| bought | the eight above; one wrong answer in main; one program no longer refused; one fault of the batch |
| compiler | `ir/sentwords.go`, and the lines beside it in `share.go`, `ownnum.go`, `release.go`, `modes.go`, `schedule.go`; 294 lines written and 20 taken out, target files and comments with them |
| target | `strs_drop_last`, `shares.alone`, `drop_texts` |
| language | nothing |
| run time | a search of the count more at each table of texts given back where some text has several owners; not measured |
| compile time | owed a quiet machine |
| emitted text | none of the corpus: 299 programs on windows, each the same as before. No program of it sends a table of texts, nor reads a word in an arm and stores over it |

## Not built

A table of integers of any size in a message; a join of a table made each round with one made before; words whose bytes a kept function reads.
