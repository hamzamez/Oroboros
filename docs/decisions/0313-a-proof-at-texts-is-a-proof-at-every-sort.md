# 0313 — A proof at texts is a proof at every sort of rows

Date: 2026-12-29
Status: Accepted (the algebra's; no change to the surface)
Follows: [ADR 0311](0311-a-definition-over-sets-is-a-family.md), [0181](0181-a-sort-owes-its-comparators-law-over-its-elements.md)

## Context

A definition over sets is a family, and each member is proven at its own sets (ADR 0311). `sort.by(S, t, c)` at records was proven nowhere: its claims count how often a row stands in a table, and the logic has terms for integers and texts and none for a row. Giving it one would put every row's parts side by side in each symbol of the prover.

But the sort does nothing with a row. It moves it, compares it with another by `==`, and gives it to c. What can be proven of such a function at one sort is true at every sort, because it cannot tell them apart (Reynolds 1983; Wadler, "Theorems for free!", 1989).

## Decision

1. **A member at a sort of rows is proven by the member at texts.** Of an unknown text the prover knows only whether it is equal to another ([textno](../../gauntlet/results/textno-2026-12-29.md)), and texts are countable and without end, so the rows of any table go one to one into them. A claim that holds of any texts holds of what they stand for.
2. **Of what can be written down.** Any set of the language whose `==` is the diagonal ([0186](0186-equality-is-the-diagonal.md)) goes one to one into the texts: numbers with a point, whose doubles have no NaN and one zero ([0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md)), tables, rows and variants, as integers, texts and truth values do. A function is none, nor is what the host owns: its double's NaN is not even itself. *(Until 2026-12-30 a number with a point was left out, for the host's double's reason, and a table of prices could not be sorted, [comparing](../../gauntlet/results/comparing-2026-12-30.md).)*
3. **Its body is staged at its own sort all the same.** One that adds two elements is refused at records, whatever is proven at texts.
4. **Functions of the logic and theorems are families too**, `count(S, t, n, x)` and `alike(S, a, b, n)`: one is made where it is used, and calls itself at the set it is of. One nothing uses is asked of nobody, as ADR 0311 has it.

5. **The premise is asked in the proof**: that the body is of texts. A proof at texts types the body there, what each operation is given, what it answers, the arms of a choice and what is written where a text stands. Until 2026-12-29 the claim alone was proven, and `fn next(S, t) (r ∈ S) { t[0] + 1 }` gave 6 of the set 0..5 ([makeselement](../../gauntlet/results/makeselement-2026-12-29.md)).

6. **A function of the logic is asked the sorts of what it is given**, as a theorem and a call that runs are.

## Why not

- **A sort of its own for an unknown S**, with a predicate for "is in S", under which a family would be proven once and no member again. It is the better end: a family would be proven where it is written, whether called or not. It needs invariants sought of the predicate, where ranges have intervals to give them, and is put in [not-built](not-built.md).
- **A row as several terms in every symbol.** A symbol of two tables of two columns and one of four arguments would have to be told apart in every rule that reads one.
- **A claim of rows left unproven**, trusted because the sort at integers is proven. That is the same argument with the premise left out: integers have an order and a sum.

## Consequences

- A library's functions over any set are proven at records at the cost of one proof at texts, stored as any other's.
- [sortany](../../gauntlet/results/sortany-2026-12-29.md).
