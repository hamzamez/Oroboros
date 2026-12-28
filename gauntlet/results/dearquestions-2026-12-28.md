# A question that has gone long looks for its answer

2026-12-28. The answer of a long arithmetic question has been stored once a machine since [the 26th](answers-2026-12-26.md), but only where the question has more than 300 facts. The others go to the quick procedure (`presburger`, `Quick`), and no answer of its was ever stored.

**What was asked, counted.** 240 tests of the 2,689, drawn at random, with each question written down: 1,005,640 of them, 650 s.

| | questions | seconds |
|---|---:|---:|
| the quick procedure, under 1 ms | 952,384 | 31 |
| 1 to 5 ms | 37,295 | 71 |
| 5 ms and more | 6,884 | 158 |
| the two others, stored already where 20 ms | 9,077 | 390 |

So a look at the store before each question costs more than the short ones do, and there are nineteen short ones to each that is not. **A question looks once it has gone 2 ms**, one time, in the midst of its search; if it is answered there the search ends, and if it is not and takes 5 ms in all, its answer is stored.
The last search, of few facts at a time, is stored too where the facts are fewer than 300.

**No verdict changes by it**, for an answer is a function of its question and of the procedures' text. Two things that rests on are asked: that a context which has answered others searches as a new one does, choice for choice and step for step (`TestAnAnswerIsOfNoHistory`, 400 random questions), and that an answer is of the procedure it was asked of (`TestAnAnswerIsOfItsProcedure`, whose
fault gives one procedure another's).

## What it bought

119 tests, their answers stored and nothing else, as a check meets a compiler that has changed; processor time, the two forms in turn, twice:

| | without | with |
|---|---:|---:|
| `cmd/build`, 81 tests | 544 s, 551 s | 517 s, 510 s |
| `cmd/gen`, 22 tests | 196 s, 202 s | 177 s, 178 s |

Six per cent and eleven. **Not taken**: a question asked again with its variables numbered otherwise. Of the 650 s, 107 were asked again in the same process as they stood, and 207 but for the names. To answer the second kind, the question itself would have to be asked under names of its own, or the store would decide what a bounded search finds.

## Paid and bought

| | |
|---|---|
| compile time | above, where a program is compiled again with a compiler or a text that changed; the first time a dear answer is written, a file of a byte |
| compiler | about 90 lines |
| emitted text, proofs, refusals | none, by what it is; the corpus is asked by the batch's check |
| language, rules | none |
