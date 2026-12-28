# 0308 — A record set is exact, the operators on sets are membership, and a law is said once

Date: 2026-12-27
Status: Accepted (hamza, 2026-12-27, reading `next/algebra` and `next/fold` with the book's session; "we have to define the ops on sets well, everything rests on them. Union, intersection and the rest should be the same everywhere"). What of it is built is in Consequences.

## Context

`next/algebra` writes the record of a way four times and the two laws of a monoid three times. The reason is a refusal: a set of records of functions that has laws may not be narrowed, though a set of anything else may. The operators ∪, ∩ and ∖ hold between ranges and nowhere else.
And `record { l ∈ S }` had two readings: of data, exactly these labels; of functions given at a parameter, at least these.

## What it is

A set is its membership, and the operators are read through it:

    χ(A ∩ B) = χ(A) ∧ χ(B)      χ(A ∪ B) = χ(A) ∨ χ(B)      χ(A ∖ B) = χ(A) ∧ ¬χ(B)      χ({x ∈ A : φ}) = χ(A) ∧ φ

A record is a function whose domain is its labels (Lamport's TLA+), so a set of records is a set of functions of one domain. A set of models is a signature with equations, and a law over a smaller signature holds of a model's reduct exactly when it holds of the model (the satisfaction condition, Goguen and
Burstall 1992).

## Decision

1. **`record { l ∈ S, … }` is the records with exactly these labels**, of data and of functions alike.
2. **A record with more labels, given where fewer are asked, is cut to those asked.** That is a rule of giving, and no property of the set: a group is not in `Monoid(S)`, and may be given where a monoid is asked. Nothing new is owed, by the satisfaction condition. One rule for data and functions.
3. **∪, ∩, ∖ and separation have one meaning on every kind of set**, by membership. ∩ adds laws and never labels: two sets of records with different labels meet in ∅. A union of two sorts stays refused, saying that it needs a tag when the program runs (`'a(T) ∪ 'b(U)`).
4. **A law is a function of the logic, said once, and a set is its record and its laws by name**; a refusal names the law:

       fn commuting(S, op) { ∀ a, b ∈ S : op(a, b) == op(b, a) }
       set Commutative(S) = set { m ∈ Monoid(S) : commuting(S, m.op) }

   Its header is a definition's own (hamza, 2026-12-28): `S` has no `∈`, as any parameter that takes whatever it is given; `∀ a, b ∈ S` is `∀ a ∈ S : ∀ b ∈ S`. The set given may be a range, a union or a separation, `set { x ∈ 0..8 : x mod 2 == 0 }`.
5. **A way to write the open set is left for later** (CDuce's `{ a = Int .. }`). Adding one changes no program written before; closing an open one would.

## Why not

- **At least these labels, everywhere** (Cardelli 1984): then ∩ of two record sets joins their labels, and `Group(S) = Monoid(S) ∩ record { back }` reads well. But a set would then not say what is in its elements: equality of two of them, and what a table of them holds, would be open too.
- **Exact for data and open for functions**, as it was: two meanings for one spelling, and which one a reader has depends on what a label holds.
- **A label too many refused where the record is written out at the call** (TypeScript): a second rule, and it can come later.
- **A larger record refused at a call**: a group could not be given where a monoid is asked but by writing it again.

## Consequences

- Built (2026-12-28, [setops](../../gauntlet/results/setops-2026-12-28.md)): items 1, 2 and 3, and item 4's laws over `Int` by name in one file. What is given to a lent parameter is not cut, since it would come back without the rest, and a failure nobody looked at is not cut away, it is refused.
- Built (2026-12-28, [laws](../../gauntlet/results/laws-2026-12-28.md)): item 4 whole, the laws of `next/algebra` and `next/ways` said once each. A refusal says the law's name and, where it finds one, the instance that breaks it.
- **Owed**: an operation given over a set with a condition is asked to stay in it at the elements of the set it was cut from ([not-built.md](not-built.md)).
