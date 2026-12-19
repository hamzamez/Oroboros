# 0252 — A constant is the literal of the least row that holds it and its uses

Date: 2026-12-19
Status: Accepted (hamza, 2026-12-19: "I will take B"). Narrows [0157](0157-a-constant-of-z-is-the-hosts-own.md) by
[0211](0211-a-closed-constant-in-u-is-the-unsigned-words-literal.md)'s rule, read one row up.

## Context

An integer past `int64` is written in the IR as its numeral, Horner's form over 10¹⁵ (ADR 0156 item 3). Each piece of that form is
a value, with a row of its own, and two programs met what that costs:

- `if x > 2⁶² && x < 2¹²⁵ { x / 2⁶² }`, x a sum the double word E holds: the rung took every closed constant past U as supply (ADR
  0211 spared U's alone), the comparison joined x to 2¹²⁵, and x, its quotient and the function's result were integers of any size.
  Without the second test x is two words and the result an `int` ([andguard](../../gauntlet/results/andguard-2026-12-18.md)).
- `if x > 5 && x < 2⁶³ { … }` on windows, x a product of two words: refused, W6. The numeral is made once in the test and once
  before the branch, and 9223·10¹⁵ + 372036854775808 made twice is two values to the verifier, which knows one literal from its
  digits and not two sums. The program is correct.

On Go the first program's neighbours, whose x stayed in E, computed 2¹²⁵ in about fourteen operations before comparing with it.

## Decision

c ∈ ℤ is a nullary operation, and it has a realization in each row that holds it: S's, U's and E's literal, and ℤ's the host's
constant (ADR 0157). Which one is ρ's answer, as for any value: **the least row holding c in which each of its uses is
realized.**

1. **A closed constant is no supply to ℤ where E holds it and E's selection takes each of its uses.** It supplies ℤ elsewhere, as
   before: where it leaves its function or is stored or joined with what E does not take, it is the host's own (ADR 0157).
2. **A use held in ℤ spells the constant there itself** (`bigConst`), as ADR 0211 item 2 has it of U. A constant is its own value in
   every row, so no conversion relates its spellings, and one constant with two uses may have two.
3. **In U and in E a closed term is its literal**: after the words are chosen, a closed operation whose value lies past `int64` is a
   constant of its row, and the pieces nothing reads are gone. Two spellings of c are then one literal.
4. Legality is decided before this (ADR 0210), so no verdict and no count is the representation's.

## Why not

- **Every constant past the word ℤ's** (as before): one literal takes the value beside it into allocated integers, and changes a
  function's host type.
- **Two words at an export too**: uniform, and the host's caller is handed a pair to put together where the host has an integer type
  of its own. Never lower further than the target requires.
- **The verifier taught to evaluate closed sums**: W6 passes and the program computes the numeral at run time, twice.
- **The row chosen at the constant, ahead of its uses** (the first attempt, 2026-12-18): E's prediction is of E's uses; where the
  rung then took one of them, the constant was a word operation no row proved. Item 2 is what it lacked.
- **A literal of any size as a term of its own**, so that no numeral is ever written: ADR 0156's "why not", unchanged.

## Consequences

Built 2026-12-19 ([constrow](../../gauntlet/results/constrow-2026-12-19.md)): both programs compile in two words; the guard runs 26
times faster on Go and 37 on windows. More values being E's, what E lacked was met: a shift right by a count of the run, refused on Go
and the JVM, is the theory's now. A literal is written as its integer's decimal at every width, since a spelling that is right at one
width only was a wrong answer at another.

Where a target has no double word or no unsigned word of its own (JavaScript, windows32), the constant's digits are already the
pair's, and nothing changes.
