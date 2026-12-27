# 0205 — A place is a static value

Date: 2026-12-01
Status: Accepted (hamza, [rewrite-research.md](../rewrite-research.md) L2, L3). Built with the evaluator; item 4 on 2026-12-08
([aroundjump](../../gauntlet/results/aroundjump-2026-12-08.md)), the reader having still refused it. P1 amended by [0307](0307-a-blocks-cell-lives-with-what-reaches-it.md): a place goes with a function that reaches it.

## Context

A cell or a buffer could be mentioned by a λ in six positions and no other (local.md §3, R0–R4, M1–M4, ADR 0133, 0143, 0144), each a rule of the translation
that erased it. `var n := 0; add = fn(x) { n := n + x }; add(1)` was refused, because S could not say which version of n the λ means. An evaluator has the
store beside it: the λ means n's at the call.

## Decision

1. A place is a value of the static level, as a function is: a λ may capture one, a name be bound to one that captures it, a definition take and return one.
2. Three rules: P1 a place does not leave its scope; P2 two places lent to one call do not overlap; P3 a buffer's version is not read once it is written over
   (spec/eval.md §7).
3. A name bound to a place's value by `=` is the value at that moment, as before. Of a buffer, P3 says until when.
4. A `var` may stand around a jump. A buffer is no region: `new`, `set`, `freeze`.
5. A binder may shadow a state binder: names are positions.

## Why not

- **R0–R4 kept as the surface's rules**: each was the translation's, and none protects what P1–P3 do not.
- **P3 by copying**: a hidden allocation.
- **Two `inout` of one place, by reference**: it has a meaning, and another by copy; P2 keeps it refused.

## Consequences

Supersedes local.md §3's refusals, ADR 0052's R0–R4, ADR 0144's expansion and M4 as rules. Amends 0139 and 0031 (a scope's product is an ordinary value).
