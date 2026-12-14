# 0240 — A value given and kept is copied

Date: 2026-12-14
Status: Accepted (hamza, 2026-12-14: "go ahead, don't stop, follow the algebra where it leads"). Completes [ADR 0096](0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md) for integers of any size on the LLVM layer.

## Context

An integer of any size is a table there, its storage freed at its death by the one that owns it. A loop's variable, or a choice's result, takes what flows into it. The rule was "moved once on every path", and two things broke it:
- **`again(i + 1, b4, b3, b4, b1)` moves b4 twice at one place.** The pass compared the moves' places, so it counted one; W11, its checker, by the same function. Both variables owned the storage and each freed it: the process printed every answer right and died of a corrupt heap. Found by the first run on windows of the random programs of
  big integers, 2 in 300.
- **A value used after a loop or a choice has taken it** has two owners, so the pass gave it none. Neither it nor anything that ever came to the variable was freed: 782 MB in a million rounds.

## Decision

1. **A move is counted by how often the value is given**, not by where.
2. **What is given while something still has it is given as a copy** (contraction: in linear logic A → A ⊗ A is not free, and is written). An integer is immutable, so its copy is it, and no program can tell. So is a parameter's own value, where it joins what the function made.
3. Nothing is copied where nothing would be freed: a choice of two constants.

## Why not

- **A count of references.** It is an addition at every use, to spare a copy at a few.
- **The loop's variable made to borrow at first and own later.** One name, two kinds of owner, told by a flag at run time.
- **Leave it unfreed**, as the rule did. Sound, and a program that runs for a day does not run.

## Consequences

- The four shapes measured keep to 2 MB, where they took 79 to 782, at the same time; the digits of π are as fast.
- A text has the same law, and is copied only where a constant is ([ADR 0117](0117-a-string-is-the-table-of-its-utf-8-and-its-operations-are-the-languages.md)'s tables). A text used after a loop has taken it is owed.
- A table of numerals ([ADR 0189](0189-a-table-is-represented-position-by-position.md) item 6) and a constant text keep their own passes, the same rule written three times. It is one rule, for the one set of owners (the note's step 7).
