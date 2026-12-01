# 0207 — The gate while the compiler is rewritten

Date: 2026-12-01
Status: Accepted (hamza, [rewrite-research.md](../rewrite-research.md) §4.4)

## Context

Emission is byte-identical by default (CLAUDE.md), which the rewrite cannot be and should not try to be: it would rebuild the old compiler's accidents.

## Decision

For the rewrite's length the new compiler is judged by what a program means: the same outcome on every program × target (but for ADR 0204 to 0206), the same
answers in the differential and the random programs, no proof lost, the gauntlet's time within 5%, and the code's size. The old compiler stays judged by its
baseline. The last step records a new baseline, once. A wrong answer found is fixed in both. No language feature is added before step 3.

Each planted fault's witness is kept as a program both compilers run; a fault is planted in a clause of the evaluator, a transfer of the decision or a row of
ρ, not in a rewriting rule.

## Why not

- **Byte identity**: above.
- **A branch**: main would move under it. The new packages are beside the old ones, and nothing imports them until they are called for.

## Consequences

`cmd/check` gains a step, `eval`, that holds what the new compiler accepts and answers, never lower than it was.
