# 0239 — What is known is carried, and a fit is owed where a value is read

Date: 2026-12-14
Status: Accepted (hamza, 2026-12-14: "yes, I agree to both, go ahead, don't stop, follow the algebra where it leads"), of [carried-research.md](../carried-research.md) §6. Completes
[ADR 0150](0150-a-set-is-a-claim-and-rho-alone-chooses.md), and [ADR 0035](0035-a-compiler-library-is-a-theory-checked-once.md) where it is copied. Built in steps, each with what ends it (the note's §5).

## Context

Five false claims were found accepted in two days, and windows refused 4 of 10 correct programs drawn at random. Measured, nothing was lost between the compiler's passes. One place did not ask another:
- `assert a - c + b <= 1000 && a - c + b >= 0` is proven, and the next line, `a - c + b`, refused. Of the 48 orders of a sum of four words whose value is proven in 0..1000, 6 are accepted;
- a step of the compiler's library, copied into a program, is decided again by the program's facts;
- a value that a test has given a name is on no pass's list of uses.

## Decision

1. **One store of facts.** An interval is a formula and an operation's fit is a claim, asked as any claim is. The prover's core alone makes facts, each with the place its derivation gives it.
2. **What is proven of a library's step under its parameters' sets holds of every copy whose arguments are in them**, and is carried there.
3. **A fit is owed where a value is read, and not at each operation**, on a target whose word is the ring ℤ/2ⁿ. +, − and · are its operations, right modulo 2ⁿ whatever lies between; a quotient, a comparison, a shift right, an index, a conversion, a print and a boundary read the integer, and owe that it is in the word.
4. **Every claim is numbered from the program's text**, and ends proven, run, believed with its reason, refused, or not reached.
5. **First the law as tests**: acceptance, and how a value is held, do not change under a list of changes that keep the meaning. Each is a theorem or is owed, with its name; and every fact a proof takes is run.

## Why not

- **A fit at each operation, with the facts better.** A sum's intermediate may truly pass the word: `x * y - x * y + 1` is 1. No fact cures it, and fixed limbs or a double word for it is work for nothing.
- **The whole table of representations now.** The ring's word is its first row and is needed by 3. The others wait for the criterion in the note's step 7, fixed before it is measured.
- **The prover's core first.** The tests of 5 are how one would know the core is right.

## Consequences

- Programs refused today for an intermediate compile. None that compiles is refused, and no answer changes.
- On JavaScript each operation owes its fit as before, a Number's sum being rounded; but for the 32 bits its operators compute in.
