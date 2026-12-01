# 0204 — A line owes what it says, where it says it

Date: 2026-12-01
Status: Accepted (hamza, [rewrite-research.md](../rewrite-research.md) L1). Not built: with the evaluator's claims.

## Context

`d = a / b; if b != 0 { d }` is accepted, and with `d + d` refused; `x = t[i]; 7` is accepted whatever i is (finding 237). β substitutes what is read once, so
an obligation is owed wherever its term ended, and one nothing reads is owed nowhere. The verdict depends on how many times a name is read.

## Decision

A binding, a statement and an argument are evaluated where they are written, and what they claim is owed there, read or not. A λ's and a rule's body is not
evaluated where the λ is written: it owes at each application.

## Why not

- **As it was**: no law a program can be written to.
- **Lazy evaluation** (call by need), where `d` is owed where first read: a verdict of data flow, and an effect's order would be another rule than a claim's.
- **The unread left alone**: dead code is then where a wrong claim hides (findings 80, 81 and 224 were this).

## Consequences

Amends ADR 0071: that work stays where it was written is the meaning, not a property of β. A program that leaned on the other moves its line under its guard.
