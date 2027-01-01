# 0332 — A power with a negative exponent is its number

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02). Extends [0185](0185-the-power-is-the-monoid-homomorphism-of-n-into-z.md). **Built**: [negpower](../../gauntlet/results/negpower-2027-01-02.md).

## Context

`2^-21` was refused in a program, since `^` owes `n >= 0`. In a host's `ensure` it was passed over in silence: the promise was not read, and the program that rested on it was refused with no word of why. `1 ÷ 2^21` was read in both.

## Decision

`x^n` with n < 0 and x ≠ 0 is 1 ÷ x⁻ⁿ, a number of ℚ, **where both are known while the program is read or staged**. ADR 0185's homomorphism from (ℕ, +) goes over to (ℤ, +) exactly where x has an inverse, and in ℚ each x but 0 has one. It is a numeral like `0.125`: an end of a set, a claim, a term of a rounding. `1^-3` and `(-1)^-3` are integers still.

`0^-1` stays refused, and so does `2^-n` of an n known only when the program runs, which owes `n >= 0`.

## Why not

- **Refuse it in a host's `ensure` too**: one rule, and the worse one. The number has a meaning and a declaration needs it.
- **`2^-n` of any n as a number of ℚ**: the operation's answer would be an integer or a fraction by the sign of a value, one operation of two sets.
- **A power of a number with a fraction**, `1.5^2`, `x^2` of a double: each product would be rounded or held exactly, which is for the program to say. Nothing needs it yet.
