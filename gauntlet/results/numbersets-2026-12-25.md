# A set of numbers is a claim wherever it is declared, and a pure call writes its cells

2026-12-25. Two wrong answers the book's session found in main (its findings 376 and 377), and what stood beside them (378, 379).

## A result in a set of numbers

ADR 0072: a declared result is a claim decided at its definition. ADR 0291 item 3: x ∈ F is an obligation. A header was read as claiming something only where its set was a range of integers, so of a set of numbers nothing was asked: a double was answered where the header says `num.F32`, a double of any size where it says two ends, and thousandths where it says hundredths. A parameter was asked.

- `saysOf` counts a set of numbers (`eval/define.go`).
- A membership stands in a claim under a tag, or of a table's every element, and there the prover has no word for it. The doubles' domain answers for the value at it: what it proves is true of every value the name has, so it is true whatever stands around it (`ir/member.go`).
- What makes an element of a rule, a rounding, the logic has no word for either. Such a rule is owed element by element, where each is made; a tuple and a record component by component; a table written, each element.
- **A membership asked of a table's element was answered "true"**: `inNumbers` knew a constant and a value and took all else as in.
- An integer given where a set within F64 is wanted is decided by its own interval.

## A pure call writes the cells it answers through

A C function that answers a struct is a call that writes a cell (ADR 0291), and `pure` is of the declaration as a program sees it. The effect of the call was read from `pure` alone, so it wrote nothing, was done by nobody, and was left out. It was wider than the finding: an ordinary `&r` of a pure function was lost where the function's own answer was not read. A call writes each cell it is given, pure or not, but one it is given only to read.

## Beside them

- `-x` of a double is one: F64 and each format in it are closed under negation, so it is a rounding onto F64 that is exact.
- A constant refused is said by its value, `0.1 is not in it`, and a double inside the ends of a set of fewer digits is told so and to be rounded.
- A definition that answers a set of numbers is now decided on its own, and one was refused for a divisor its `where` says is not 0: the rule of a quotient asks what is known now ([flagrow](flagrow-2026-12-25.md)).

## Paid and bought

| | |
|---|---|
| Wrong answers | two, in every form asked: 12 pairs of a right program and a wrong one, and 3 forms of a pure call |
| Refusals changed | the 12 wrong ones are refused; `-x` of a double is accepted |
| **Refused now, and right** | a definition given a table of decimals that answers a set of decimals: decided on its own, a table of decimals has no representation (numbers.md §9). It was accepted, believed |
| Planted faults | four: PlantNumbersSayNothing, PlantElementOfNumbersTaken, PlantPureWritesNoCell, PlantNegationUnheld |
| Compile time, emitted text | the emission check of the batch |
