# 0328 — A rounding's braces in a tail may jump

Date: 2026-12-31
Status: Accepted, as [0202](0202-a-choice-in-a-tail-is-a-tail-when-its-arms-are.md)'s rule asks it; hamza is told of it with the batch it is in. **Built**: [ongo](../../gauntlet/results/ongo-2026-12-31.md) §"A jump through a rounding".

## Context

`round(F64) { i >= n … again(i + 1, s * 0.5 + 1) }` was refused: "round(S) { … } is a value, so its body does not jump: write the `again` outside it". The raylib session met it in its shaders (its wall 36), where a round of a loop is mostly arithmetic, and each number had to be brought out
of the braces by a name before the `again`.

The sentence is not so. `round(S) { body }` is no operation on the value of `body`: it rewrites the operations *written* in it (ADR 0086 item 6, [numbers.md](../spec/numbers.md) §3). `round(F64) { 1 }` is 1 and no rounding is done.

## Decision

1. **The Tail sort is closed under a rounding's scope**: `round(S) { t }` is a Tail where t is one.
2. **What it means is what it meant**: D rewrites t as it rewrites an expression. So it goes through a jump, `round(S) { again(a, b) } = again(round(S) { a }, round(S) { b })`, through a name, a choice, a `case` and a `var`, and what the jump hands on that is an integer is as it was.
3. **Only in a tail**, as ADR 0076's item 3. Nothing may wait for it: `round(S) { again(a) } + 1` is refused.

## Why not

- **Leave it, since names say the same**: they do, and that is why it is sound. One term had two verdicts by where its braces stood, which is what ADR 0202 ended for `if`.
- **`round(S, again(a, b))`**: that is an operation on a value, and a jump has none.
- **A rounding said once for a whole program or function**: IEEE's reading would then be unseen where the arithmetic is. The scope is lexical, and stays so.

## Consequences

- One new tree, `TRound`, which D takes away; below the reader nothing knows of it.
- A shader's loop is written with one pair of braces a round.
