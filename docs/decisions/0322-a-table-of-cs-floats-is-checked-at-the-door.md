# 0322 — A table of C's floats is checked once, at the door

Date: 2026-12-30
Status: Accepted (hamza, 2026-12-30). Built, with [ADR 0323](0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md)

## Context

C's `float` holds the numbers of `num.F32` and also NaN, +∞, −∞ and −0. One float a C function answers is taken in by `num.of_double`, which asks whether it is a number and answers an `Option` ([ADR 0291](0291-a-format-within-f64-is-a-set-held-as-a-double.md) item 6). raylib is given and gives tables of
them: `DrawLineStrip`'s points, a mesh's vertices, samples.

The proposal was that a function which writes such a table gives back numbers only where its page promises them. hamza: the goal was to check at the door and prove everything that can be proven, so where a primitive may give something that is no number, it is checked while the program runs, by a wrapper
over the primitive.

## Decision

1. **The declaration says what C has**: `Array(llvm.float)`, or a record of `llvm.float`. No more is claimed of C than C does.
2. **A table C only reads may be of a smaller set**: `Array(num.F32)` is given where `Array(llvm.float)` is asked, since F32 ⊆ `llvm.float`, with no copy and nothing asked.
3. **A table C writes is of C's floats**: its set is the join of all that is put in it, by the program and by C, so a table the program makes is of `llvm.float` from its birth where C will fill it, whatever numbers it held first, and what is read of it is no number until `num.of_double` says so. One that comes from elsewhere, a header's `Array(num.F32)`, is refused there: its owner would go on reading numbers.
4. **One check takes the whole table in**: a function of the library, a table of C's floats to `Option` of a table of `num.F32`, `'some` where every element is a number. It is `num.of_double` of a table. After it each element is a number, known, and nothing later asks again.
5. **A wrapper is that function round the primitive**, written in the language beside the declaration, so a program calls the wrapper and is given numbers or `'none`. Where the function's page promises numbers, its declaration says `num.F32` with the page as evidence, and there is no check.
6. **What a program does with `'none` is the program's**: it is not stopped, and no element is made a number it was not.

## Why not

- **Numbers only by the page's promise**, the proposal: a page that is silent would leave the program asking at each element it reads, in its proofs too, where one pass settles it.
- **A NaN made 0 at the door**: an answer nobody gave.
- **Stopping the program**: a bad sample is the program's to deal with, as a bad byte in a text is.

## Consequences

- The function is `num.numbers(S, t)`. It fills a table of its own, since −0 is 0 there: 2 ns an element, where the same loop in C is 1 ns ([ctables](../../gauntlet/results/ctables-2026-12-31.md)).
