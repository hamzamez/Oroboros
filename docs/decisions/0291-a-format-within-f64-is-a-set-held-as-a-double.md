# 0291 — A format within F64 is a set, held as a double and narrowed where it is stored

Date: 2026-12-24
Status: Accepted: it is what [ADR 0188](0188-the-numeric-sort-is-the-field-q.md) items 3 and 4, [bases-research](../bases-research.md) §3 and [floats-research](../floats-research.md) §2.5 decided, and hamza set its program, 2026-12-24: raylib, whose C API takes and answers `float` in 227 of its 619 functions.

## Context

`fixed(d, R)` is built and `float(b, p, emin, emax)` was not, F64 alone standing for it. C's `float` is float(2, 24, −126, 127).

## Decision

1. **`float(2, p, emin, emax)` is a set of the language**, {m·2^(e−p+1) : |m| < 2ᵖ, emin ≤ e ≤ emax}, its four arguments constants. `F64` is its instance at (53, −1022, 1023), one set with two spellings. A program names C's: `set F32 = float(2, 24, -126, 127)`, and `lib/num` does, `num.F32`. A separation of it by
   constant bounds is the same grid between two ends, as F64's is.
2. **It is a set of numbers and no sort** (floats-research §2.5, reading (b)). F ⊆ F64 where p ≤ 53, emin − p + 1 ≥ −1074 and emax ≤ 1023, and there its elements are held as doubles. So `x + y` of two of them is N's exact sum, as of any two numbers, and leaves F: it stands under a rounding, `round(F32, x + y)`.
3. **x ∈ F is an obligation**, decided on the IR beside a double's interval: what a rounding onto F gives, a constant of it, a parameter declared in it, its negation, an element of a table of it, a join of these. An integer n lies in it where |n| ≤ 2ᵖ.
4. **A rounding onto F is realized as one onto F64 is**, by a declaration whose `ensure` is `r == round(F32, t)`, its parameters' sets asked of what it is given. `fadd` of two `float`s is `ensure r == round(F32, a + b)` with a, b ∈ F32. On a host with no operation at p, Figueroa's theorem gives one: for a, b ∈ F with 53 ≥ 2p + 2, the
   double's rounded result rounded again is the operation's rounding, `Math.fround(a + b)`. It is so of + − × ÷ on two elements of F and of nothing else, so `round(F32, a * b)` of two doubles of F64 is refused, and `round(F32, round(F64, a * b))` is what a program that wants the two roundings writes.
5. **ρ is by place**, as for an integer: a target states `repr float(2, 24, -126, 127) host "float"`, and an element of F is held in it in a table, in a record's layout and at a C call, and in a double everywhere else. d is exact both ways: `fptrunc` of an element of F loses nothing, and `fpext` never does.
6. **What a C function answers is the host's `float`**, a set of its own with NaN, ±∞ and two zeros, F32 ⊆ it, and the decode is `num.of_double`, which answers an `Option`, as for a host's double.
7. **LLVM's floating instructions are declared whole** at `float` and `double` (ADR 0080 item 7), each operation's undefined result its `where`: `fptosi` where the truncation lies in the word.

## Why not

- **F32 as a sort**, C's reading: declaring x ∈ F32 where it was F64 would change what `x + y` computes, and a claim never changes an answer (ADR 0049).
- **`x + y` rounded unsaid.** It is so in C and in Go. Here no number is rounded where the program does not say so (ADR 0086), and `round(F32) { … }` says it once over a whole expression.
- **Held as `float` everywhere.** Each arithmetic on it under F64 would then widen, and an operation under F32 is one instruction either way. By place is what a narrow integer already does.
- **Radixes other than 2**, `float(10, 16, −383, 384)`: not within F64, so another representation, and no program asks. Refused, saying so. `half`, `bfloat` and the 8-bit formats are sets by item 1 already, and each is stored at its own width where a target states its `repr`.
- **`fp128`**: not within F64 either, and only LLVM has it, in software.
