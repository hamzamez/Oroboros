# What a host may keep is alive at the end: 2026-12-27

The last part of [ownership-research](../../docs/ownership-research.md)'s steps: the run with storage did not know a host that keeps, nor a definition that gives one what it was given. Two of the three wrong answers that document began with were of these kinds, and each was mended with programs of its own. Nothing looked for a fourth.

## What was built

A call of a C host's whose declaration does not say it gives a table or a text back **may read it whenever it likes**. So the run keeps what such a call was given, and reads all of it when the program is done: a cell given back by then is a fault, and one still there is no leak.

The random programs of texts (`ir/heapwords_test.go`) draw four things more: a text given to the host; one given to `note`, a definition that gives it on; a table made by a definition and given to `mark`, which gives it on, and read after. `TestWhatAHostKeepsIsAliveAtTheEnd`, `ir/heapheld_test.go`.

**Found: nothing.** 200 programs, 800 runs, beside the 16 programs a check draws anew. Each of two faults planted is seen within twelve programs: a text's row not asked (`PlantHostKeepsNoText`), and a definition said to keep nothing (`PlantProgramKeepsNothing`).

## What failed first

- **The second fault was seen by no program of texts.** A text given to a definition is the definition's to give back, and it asks its own row, so the caller's is read by nobody. A table is its caller's. The programs had to draw tables.
- I read that for a leak for a quarter of an hour: the caller gives nothing back, and the definition does, on the page before.

## Not built

- A function the host keeps, whose captures live on. The wrong answer of that kind was Go's, of a number's object used again, and the run with storage is of Windows. What Go keeps is held by programs that run (`cmd/build`).

## Paid and bought

| | |
|---|---|
| **compiler** | nothing: tests alone, about 170 lines |
| **check time** | 21 s of one processor |
| **bought** | the row that says what a call keeps is asked by a judge that does not read it |
