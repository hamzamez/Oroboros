# A failure that is held is used: 2026-12-22

[ADR 0262](../../docs/decisions/0262-what-is-held-is-used.md), from [held-failures-research](../../docs/held-failures-research.md). A failure put in a `var`, a pair, a record or a table was dropped in silence, in main too, and is refused:

```oro
var r := half(n)
r := half(3)
```
```
oro: f, line 5: r holds the result of half, a value of a relevant type (spec/errors.md §7), and on some path nothing reads r before it is written again or its block ends: use it first, or discard it with ignore(…)
```

## What was built

- **One backward walk** (`eval/held.go`) for names and places, in place of the one for names. A binder in it is the thing asked of, a component of it, a function written there, or nothing. A definition lent the place, or given a function that writes it, is walked at the call.
- **What a value owes** is read off the value: a record by its fields, a tuple or a table whole.
- **A join keeps what its arms owe at every depth.** It was put back on the outermost value after the join, at two places, so a `var` or a record's field joined owed nothing.

## What failed first

- A pattern was walked as a callback, run any number of times, so `case r { 'ok(v) -> { r := half(i) } … }` was refused. A value applied is a product taken apart, and its continuation runs once.
- A record lent with `inout` was not followed: only some definitions hold a `Borrow`, and which parameters are lent is the header's to say (`modes`).
- The random test compiled each program, 0.12 s each, and was stopped after more than three minutes. It asks the walk itself now, 400 functions in one module, in 0.2 s, and compares every store where it compared the first refused.

## Witnesses

- `TestStoresAgreeWithTheirPaths`: 400 random programs of stores, reads, choices, loops and crashes a run. The stores the walk finds lost are those a run forward over every path finds, each and no other. 24,000 programs agreed. `PlantRoundUnasked`, `PlantStoreKeeps` and `PlantEveryPathOneArm` disagree. It has no records, functions or lent places; the next has.
- `TestAFailureHeldIsUsed`: 16 refused and 11 accepted, with six faults.
- `TestTheEvaluatorsRelevanceIsUsages`: 1,608 parameters of the corpus, the new walk held to 𝒰 as the old was.

## A second slow test

`TestARationalOfAnySize`, the slowest of cmd/build, alone: 63 s → 28 s. Two faults were shown on windows by the whole program, and a fault builds the big numerals' theory again, 10 of its 12.5 s. The program's last line shows both without it, 0.3 s each. Each is checked for its reason now (W5, W14), where any refusal passed.

## Found on the way

**A table's rule with an effect** runs once a read: `t = array { { io.print_int(k); k } : k ∈ 0..3 }` prints nothing where t is not read, and twice where `t[1]` is read twice. effects.md says once, where it is written. Fixed after it, [ruleeffect](ruleeffect-2026-12-22.md).

## Paid and bought

| | |
|---|---|
| bought | a failure held and lost is refused; 35 s of a check's tests |
| the corpus | byte-identical; the same programs refused |
| refusals changed | programs that lose a failure they hold |
| compile time | not measured: the walk is made only where a value that owes is bound or stored |
| compiler | one file, `eval/held.go`, and the old walk deleted |
| language | no word; errors.md §7.1 to §7.4 say it |
