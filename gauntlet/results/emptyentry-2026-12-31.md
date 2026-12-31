# A second program for `next/json`, and what it met: a list that begins empty (2026-12-31)

[examples/json/tasks.oro](../../examples/json/tasks.oro) keeps a list of tasks as JSON in a file between one run and the next: `add TEXT`, `done N`, `wait N WHY`. It is `json`'s second program (ADR 0326, question 4), and asks what the first
([fleet.oro](../../examples/json/fleet.oro)) does not: a file the program itself wrote, a variant with payloads inside a record inside a table, a file that is not there yet, one that is there and is something else. It writes beside the place and
moves the file there. It says the same on Go and on Windows.

It was refused three times, each for a reason of the compiler's.

## 1. An entry of a table that has none

```oro
fn added(t ∈ Array(T), w ∈ String) (Array(T)) { n = len(t); array { if k < n { t[k] } else { record { … } } : k ∈ 0..n } }
added(array { }, "first")        // a term is a record; one arm of a choice gives a value and another record { … }
```

The evaluator knows the table and that no run takes the arm, since `k < 0` is false of an index. It still needs a value for `t[k]`, and gave **a number**: beside a record, a pair, a field, an override, that is another kind. `t[k].id` alone was refused.

- **In code** the entry is an element of ∅: that `k` is an index is owed before it, and no run has one. So it is *no value*, what follows a crash is already (ADR 0090: k ∘ h = h), and a field, a length, an entry, an override and a set asked of no value are none.
- **In a claim** a function is total, so a read outside the domain is one value and the same for whoever asks: 0, in the shape of an entry. To take the other arm's value instead would make one read two values, and a proof about any table, used of the
  empty one, could conclude that 1 is 0.

## 2. A choice of a table of the program's and a written one

```oro
array { if k < n { t[k] } else { record { id : 5, in : array { 6 } } } : k ∈ 0..n }     // "a table of the compiler's, as a value"
```

This was so of every list of records that hold tables, empty or not. A written table is no term of the logic, so the choice had no form. What is said of a choice is said of both: v ∈ S is (p ⇒ x ∈ S) ∧ (¬p ⇒ y ∈ S), and a choice's length and entries are choices.

## 3. A quantifier in a condition

`if ∃ k ∈ 0..len(t) - 1 : t[k] == n { … }` said *#exists is not bound*. It says now that a quantifier is a formula, which a claim states and no program computes.

## Witnesses

`TestAnEmptyTablesEntryHasItsShape` (`eval.PlantNothingIsANumber`; an unguarded read is refused still), `TestARowIsAddedToATableOfRecords` (`eval.PlantStaticArmUndecided`; and `eval.PlantOneArmsSetOwed`, under which `91` passes for one of `0..90`),
`TestAQuantifierIsNoCondition` (`eval.PlantQuantifierUnbound`).

## Paid and bought

- **Refusals changed**: programs refused are accepted; one message.
- **Emitted text, compile time, proofs**: owed, the batch's sweep.
- **Compiler**: about 90 lines in `eval/`, three functions and one kind of value that only a claim has.
- **Not built**: `json.read` says 'none and not why, so the program can only say "is no list of tasks".
