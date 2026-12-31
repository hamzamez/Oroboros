# 0325 — One way of sharing a body

Date: 2026-12-31
Status: Accepted (the plan's item since 2026-12-27, agreed by hamza with the plan). **Reverses items 2 to 4 of [ADR 0214](0214-legality-per-instance-representation-per-shape.md)**, a definition kept
at the hull of its calls on Windows, and P3 of [ADR 0102](0102-factoring-never-changes-an-answer-or-a-verdict.md) with it. Built with [onceonly](../../gauntlet/results/onceonly-2026-12-31.md).

## Context

The compiler had two ways of making one function of a definition's calls.

- **The older, on Windows alone** (ADR 0214): the program is decided with every call written out; then it is staged a second time with each definition as a function, at the hull of what its calls pass; and where a pass refuses that, it is
  compiled the first way again. Legality is a call's, the representation a definition's. It cost a second staging, a copy of what the first decided, and a rule for each thing the second could see less of.
- **The newer, on Go, the browser and Windows** ([modular-research](../modular-research.md) §4): a definition's body is decided once, under what its calls pass and answer, and opened at a call where that does not suffice. It ran in entries of 300 statements or more.

## Decision

1. **A definition's body is compiled once, or written out at its calls; nothing is staged twice.** `eval/factor.go` and `ir/factor.go` are deleted.
2. **It begins at an entry of 100 statements**, counted with every call written out, where it had been 300. It is one number on every target.
3. What is left of ADR 0214 is its item 1, read as it always was: which definitions are functions changes no answer and no verdict.

## Why not

- **Keep both**: every rule about a call was said twice, and each new kind of value (a text's owner, a handle, a message) had to be taught to the second staging or refused there.
- **Keep the older one for small programs**, where the newer does not run: between 100 and 300 statements the newer gives less code, and under 100 the older saved nothing that could be measured.
- **From 1 statement**: a body that is called from two short places is smaller written out, and what is known at the call is lost for nothing (bodies-research §3).
