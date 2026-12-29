# 0318 — A table of numbers has one denominator

Date: 2026-12-29
Status: Accepted
Follows: [ADR 0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md), [0188](0188-the-numeric-sort-is-the-field-q.md), [0083](0083-a-representation-is-an-abstraction-function-chosen-by-place.md)

## Context

A number that is no integer is held as its numerator over a denominator known while compiling (ADR 0086, numbers.md §5). It could not stand in a table: a list of prices was refused, and with it a sheet's rows and JSON's
arrays of them, `Array(record { price ∈ D(2, 0..1000) })`.

## Decision

1. **A table of numbers is the table of their numerators over one denominator**, the least that holds everything stored in it. With d the map from a numerator to its number, the table is T(d) of a table of integers, for the same d at
   every place: so reading, storing, a rule and a segment are the integers' own, and no entry carries anything beside its numerator.
2. **Two names of one storage have the same denominator.** A value's join raises one side by a multiplication; a table's cannot, short of a copy, so a join, a store, a freeze and a segment equate their tables. It is the least fixed point
   of the same laws (numbers.md §5), with equations among them.
3. **Where a set is declared, its grid is the denominator**: of a definition's parameter and result, and of an ascription. A table made in the definition is made on it, and what is stored on a finer one, or a table that was given on another, is refused, naming both.
4. **An entry in a claim is read at the table's scale**: `t[i] <= 2.5` is of a table in hundredths `m[i] <= 250`, and membership in a grid is asked of any linear term as it was of a name.
5. **A number whose denominator is data** (numbers.md §6.4) is refused in a table: it is to be rounded first.

## Why not

- **A denominator beside each entry.** Two words an entry, and an addition of two entries a gcd: a rational of any size, which no program has asked a table of.
- **A copy where two tables of different grids meet.** An `if` that answers one of two tables would allocate, and write a table nobody asked for. The table is made on the common grid instead, which costs nothing when it is made.
- **Doubles.** 0.1 is none, so a sum of prices would be rounded without the program saying so.
- **A finer table taken where a coarser is declared, its entries rounded.** A rounding is written, `round(S, x)` (ADR 0086).

## Consequences

- A map's values, and a cell that a host writes, stay integers: refused as before, saying so.
- A body with a table of numbers in its header stays opened at its calls, as one with a number does.
- Built: [numbertable](../../gauntlet/results/numbertable-2026-12-29.md).
