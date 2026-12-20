# What a printer may move, and an object's state (2026-12-20)

The plan's first item: for each freedom of the printers, the fact that licenses it and the checks of the IR whose order it assumes. `unzip` had found one freedom with no such fact, a window's read. Asked of each, there was a second, and what it rested on was wrong in the logic too.

## The freedoms

The LLVM printer writes the IR's statements in their order. The Java printer binds each value where it stands. Go's and JavaScript's write a value read once where it is read (`ir/plan`, `Inlinable`), and Go's prints some loops and calls in the host's own form.

| the freedom | what licenses it | where it was wrong |
|---|---|---|
| arithmetic, a comparison, a table's length, written at its use | values, and total (a trap is bound) | |
| a read of a buffer or of a map, a pure call of one | no effect between (W7's order, by position) | |
| a read of a window, a pure call of one | the same; W18 asked the IR's order | `unzip`, 2026-12-20 |
| **a pure call of a host's object** | none: `pure` was taken for a function of its name | **below** |
| a pure call of numbers, texts and tables | its arguments are values | |
| a bignum read | no effect between, where a destination form may write it | |
| a conditional written as an expression | its arms pure and total, and what they read as above | |
| a list of arguments built at the call that spreads it | its elements defined before it | an element written in it would have moved with it: none did, and now none can |
| a loop's step in its `for` | the one addition nothing else reads | |
| a pure statement nothing reads, dropped | `pure` | |
| LLVM: `noalias` on a lent buffer | ADR 0070, one owner | |

## The wrong answers

1. **A pure call of an object, written after the call that changes it**, on Go and JavaScript. `c = S.has(s, n)`, then `S.add(s, n)`, then `if c { 1 } else { 0 }` answered 1 whatever the set held. So did Go's `fmt.Sprint(buffer)` written to after, and `Index.Lookup` of an index read in anew.
2. **A false claim proven.** Before `S.add(s, n)` and after it, `S.has(s, n)` was one proposition of the logic, so `assert before == after` was accepted; and `if S.has(s, n) { S.delete(s, n); needs(s, n) }` gave `needs` its `where S.has(s, n)`. A guard that asks it again would have been taken out of the program as decided.

Both are in local main as merged this morning. Since when was not looked for.

## What was built

[ADR 0256](../../docs/decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md). The printers keep a pure call of an object before the next call that is not pure. The logic names an object with its **epoch**, the last statement before the point that may have changed an object: a call that is not pure, a conditional or a loop
with one inside, a round of such a loop (`ir/epoch.go`). A `spec` of an object, which says what never changes, is given its name alone.

## Measured

| | |
|---|---|
| programs refused that were not (examples, the book's, the differential's, the acceptance set, three targets) | 0 of about 2,700 compiles |
| texts changed | 10, all of the acceptance set: a pure call of an object bound to a variable where it stands |
| compile time | none: 149 and 150 ms, 90 and 90, 175 and 175, 8,028 and 8,112 |

## Paid and bought

| | |
|---|---|
| run time | a variable of Go's, where its compiler would have had a temporary |
| refusals | a claim of an object's reading is lost at the next call that is not pure; no program had one |
| compiler lines | about 190, 60 of them comment |

## Witnesses

- `TestAReadOfAnObjectStaysBeforeItsChange` (`plan.PlantObjectReadMoves`): an index, a buffer formatted, a buffer counted through two calls.
- `TestAnObjectIsNamedWithItsState` (`PlantObjectsTimeless`): three claims that hold, and five that do not, each proven under the fault.

## Not built

An object as a value of the IR for each of its states, as a buffer is, which would say both of these once, and the windows' rule with them ([carried-research](../../docs/carried-research.md)).
