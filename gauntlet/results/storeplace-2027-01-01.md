# A store is into what its place holds then

*2027-01-01. A wrong answer, found while trying a table in the state of a function the host keeps.*

```oro
var t := array { 1, 2, 3 }
t[0] := { t := array { 5, 6, 7 }; 3 }
```

`t` was 3, 2, 3 after it, and is 3, 6, 7. On Windows, `s.name[0] := …SendMessageA(h, …)…` lost what the message had written into `s.name[1]`.

## The rule and the cause

[eval.md §3](../../docs/spec/eval.md) has always said it: `⟦b[i] := e⟧ = i, V ← …; σ(ℓ) := store(σ(ℓ), i, V)`. The index and the value come first, and the store is made in what the place holds **then**. J writes `b[i] := e` as `b := store(b, i, e)`, a call of three arguments, and the evaluator read a call's arguments from the left: the first, `b`, was the place's contents before `e` ran.

Where `e` wrote the same buffer by entries, the old contents were seen to be read after a store, and the program was refused (P3). That was a refusal of a right program: `b[0] := bump(b)`. Where `e` gave the place another table, or the place was static storage, of which a read is a copy, nothing was seen, and the old table was written back.

## What is built

A call that stores into a place, an entry of a table, of a map, or a removal, reads its place last (`ofAPlace`, `eval/eval.go`). A store into a component of an entry, `t[i].x := e`, reads the table again after the value.

| program | before | now |
|---|---|---|
| `t[0] := { t := array { 5, 6, 7 }; 3 }` | 3, 2 | 3, 6 |
| `s.t[0] := bump(s)`, where `bump` gives `s.t` a table | 3, 2 | 3, 6 |
| a message writes another entry while its answer is stored (Windows) | 9, 2 | 9, 70 |
| `b[0] := bump(b)`, `b[{ b[2] := 9; 1 }] := 4` | refused, P3 | run |
| `m[2] := { remove(m, 1); 20 }` | refused, P3 | run |

`TestAStoreIsIntoWhatItsPlaceHoldsThen` asks these on Go, the browser and Windows, and each again with the old order planted (`PlantStoreReadsFirst`), where each fails. `t[i].x := e` was already right for records, and `x := x + f()` still reads `x` first, which is the order of an expression.

## Paid and bought

| | |
|---|---|
| bought | one wrong answer mended on every target; right programs no longer refused |
| compiler | 18 lines |
| compile time, run time, code size | the same work in another order; the emission step compares the text |
| language | none: the specification said it |
| a rule made less general | none |
