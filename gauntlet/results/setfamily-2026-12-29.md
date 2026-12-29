# A header names a set it is given

2026-12-29. `fn push(S, t ∈ Array(S) inout, n ∈ Nat inout, x ∈ S) ()` was refused, "names S, which is no set", so a list of integers, one of texts and one of records were three. It is one definition now, a family with a member at each set ([ADR 0311](../../docs/decisions/0311-a-definition-over-sets-is-a-family.md), [setparam-research](../../docs/setparam-research.md)).

## What was built

- **A parameter that the header uses as a set is one** (`core/family.go`): in a parameter's set, the result's, an arrow's, or under a `∀`. A call makes the member at its sets (`eval/family.go`), `push(0..9)`, with 0..9 for S in its header, its claims and its body, and then it is a definition as any other: owed at its calls, proven once.
- **A call may leave the sets out** (`eval/leftout.go`), all or none, and each is the whole sort of what is given, by matching the header with the arguments. This was ADR 0066's item 2, unbuilt since October.
- **Each member's claims have numbers of their own**, so one that is never asked is told for that member, whatever another's was.

## What failed first

- **What a function given to a member answers was not owed.** `a(0..9, 0..9, n, fn(x) { x + 1 })` was accepted, 10 being no element of 0..9: the reader adds that sentence to a header whose sets are ranges, and at S there was none yet. The member adds it. A wrong acceptance, found by the test's own case and never in main.
- **Two members shared their claims' numbers**, so a claim asked of `f(0..9)` stood for `f(Nat)`'s.
- **What an element is, only the IR's types knew.** `last(t)` found nothing where t was a buffer or a parameter: the evaluator keeps the kind of an integer it made and of nothing read from a table. A sort is carried now beside each value, through stores, loops and choices, and is read by a call that leaves its set out and nowhere else, so no other rule changed.
- **A loop's result was forgotten** at the statement that writes the loop, just after its join had said it.

## What it does not do

- A set with a condition, `f(Even, n)`, is refused; so is `Int × Int` written as an argument, which is given by a name.
- An entry's table of pairs cannot be handed on to a definition, by a family or without one: "a table of rows of 1 values". Main refuses it too.
- A claim on a value that nothing uses is not asked where that value goes round a loop. Main has it too; no answer is wrong by it.
- The library is as it was: `list`, `ring`, `heap` and `sort` over S are its next step.

## Paid and bought

| | |
|---|---|
| bought | one definition for tables of anything, its claims proven at each set it is called at; `push(t, n, x)` as it was written before |
| compiler | 969 lines added, 71 taken out: 511 for the family, 458 for the set left out |
| language | one meaning for a header that was refused; no word |
| compile time, emitted text | of the batch together: [corpus](corpus-2026-12-29.md) |
| run time | none: a member is the definition one would have written |
| proofs | one for each member; one for all sets is not built |
| refusals changed | "names S, which is no set" stands where S is no parameter; four new, for a set not given, not found, of two sorts, and asked of a caller outside the program |
| rules made less general | none |
| book | chapter 14, one section, four programs |
