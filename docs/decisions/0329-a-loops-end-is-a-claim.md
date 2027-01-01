# 0329 — A loop's end is a claim

Date: 2027-01-01
Status: Accepted. It changes no program's text and refuses nothing. **Built**: [ends](../../gauntlet/results/ends-2027-01-01.md).

## Context

Whether a loop ends is decided by size-change termination (Lee, Jones and Ben-Amram 2001, `ir/sct.go`): for each way back to the loop's head, which of its numbers fall there, read off the intervals. The intervals know no relation that the program states. Euclid's gcd goes from (x, y) to (y mod x, x). The library's own lemma says the remainder is below x, the
result is proven by it, and the loop was "not proven to end". So were Heron's root, the inverse modulo n, the search for a prime factor and Stein's gcd.

It is not only a count. A claim may call only a function that ends, and a process's step, a callback and a proof must end.

## Decision

1. **Where the theorem fails, the prover is asked**, as it is asked whether a number fits its word ([0239](0239-what-is-known-is-carried-and-a-fit-is-owed-where-a-value-is-read.md)). For each number p of the loop and each way back, `p' < p` and `p' ≤ p`, and `0 ≤ p` at the head, each with all that the program claims known at its point. What falls is asked first: a way back on which no number falls ends the matter, and the rest is asked only where each has one.
2. **The answers make a lexicographic order** (Dershowitz and Manna 1979): a number that falls on some ways and rises on none of those left takes the ones it falls on away. Where none is left the loop ends.
3. **What rises to an end it has is what falls** (added the same day, [onceends](../../gauntlet/results/onceends-2027-01-01.md)): of p with an upper end N by its interval the number is N − p, and `p' > p` and `p' ≥ p` are asked. Only of a loop that falling has not brought to an end.
4. **It is asked where the loop is written**, once, of a definition whose claim is proven, and holds of every copy. One asked there and not proven is not asked of a copy again; the copy's intervals still say what they see.
5. **A question refuses nothing**, and no invariant is searched for it. What it needs beyond the program's own claims is for the program to say.
6. **It is asked before a claim's function is refused** for having a loop with no proven end.

**Why it is sound.** A run with no end takes some set W of the ways for ever. Take the first number chosen that falls on a way of W. No way of W was taken away before it, so it rises on none of them: after some round it never rises, falls for ever, and is at least 0.

## Why not

- **`decreases`, a measure the program writes** (Dafny's): each loop above has one of its own numbers for it. A loop whose measure is none of them, Dijkstra's by the places settled, can carry that number in its state today. A word for it waits for a program where that costs something.
- **A linear ranking found by linear programming** (Podelski and Rybalchenko 2004; [solvers-research](../solvers-research.md) §4 item 4): it was to be counted first, and those that the rule now proves needed no sum of their numbers, each one fact the intervals do not have. Of the loops still left 21 that are not plainly a host's were read, and none shrinks a range from both ends, which was the case it was proposed for.
- **Searching an invariant for it**: a search is the dearest thing a question costs, and the answer most often is no, since most of the loops left read a file until it is over.
- **Two numbers in order on one way**, f' = f + 1 and k' = 0, or f' = f and k' = k + 1: one program has it (`graph/touched`). It asks a pair's questions, the square of the numbers.

## Consequences

- A loop that was proven pays nothing, and a loop that is not pays at most 64 questions, whose answers are stored.
- A library's loop is asked once a machine for each target, with the library's own claims for facts: union-find's `find`, whose copies are staged without them, ends in every program that calls it.
- A copy whose arguments alone bring a loop to an end is proven by its intervals or not at all, where its definition was asked in vain.
