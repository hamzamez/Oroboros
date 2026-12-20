# The facts of a function nothing has changed (2026-12-20)

The plan's item 2, the price of `peg`. A profile of `pegjson` shows no single cost left: staging takes 3 s, and the rest is the interval analysis, which read the one function **eight times**. So the question was how many of those were of a function
no pass had changed since the one before.

## Measured first

Every program of `examples/` on Go and windows, each analysis timed and its function's text compared with the analysis before:

| | seconds of processor |
|---|---|
| the compiles | 434 |
| their interval analyses | 162 |
| **of a function unchanged since the last** | **48** |

Four callers ask nearly all of it, none ever given a changed function: the realizations of the operations that make a text (13.5 s), the double word (12.1), the obligation at each call (10.5) and ι (7.4 of 15.8).

## What was built

A function keeps its last analysis, and a pass that asks for facts alone is given those where the function is what it was. **What it was is compared and not hashed**: a copy of the body is kept and the two are walked field by field
(`ir/lastfacts.go`). So nothing can be left out of a key; a test counts the structs' fields, so that one added later is compared or said not to be read.

This is near what was removed the day before, the analysis memo ([nightly](nightly-2026-12-19.md)): a table of many functions' answers under a hash, 355 lines, off since its key was found wrong on 2026-11-28, so that nobody had measured what it would have
saved. This is one answer, on the function it is of, and dies with it.

## Measured

Best of 4, seconds, the text written the same byte for byte:

| | before | after |
|---|---|---|
| `pegjson`, Go | 6.43 | 5.34 |
| `pegjson`, windows | 12.34 | 9.69 |
| `io/freq`, Go | 4.55 | 3.64 |
| `io/freq`, windows | 8.33 | 7.78 |
| `pe/pe`, windows | 4.08 | 3.40 |
| `trp/trp` (TinyRetroPad), windows | 3.79 | 3.41 |
| `codec/base64law`, Go | 0.42 | 0.39 |

`pegjson` was 9.2 s when the plan was set; the proofs' time of 2026-12-19 took the rest.

## Paid and bought

| | |
|---|---|
| compile time | the table; 48 s of 434 over the corpus with no library stored |
| memory | a copy of the function and of its facts, one at a time |
| emitted text, proofs, refusals | none changed |
| compiler lines | 100, half of them comment |

## Witnesses

`TestLastFactsAreTheFacts`: each answer given over a corpus is analysed again, and no fact differs; a constant written over is seen (`PlantLastFactsOfAnother`). `TestLastFactsCompareEveryField`.

## What failed first

- The first build kept a function's analysis wherever one was made, and a test that plants a fault between two analyses of one function was given the first again. Only the compiler's own passes are answered so now.
- The second ruled out any function that holds a claim, and gained nothing on windows, where a program's arguments come with one assumed. A claim's formula is replaced and never written in, so its identity is what is compared.

## Not built

One decision and one choice of representation ([rewrite-research](../../docs/rewrite-research.md) §3.6, §3.7), which would ask once what is still asked four times of `pegjson`.
