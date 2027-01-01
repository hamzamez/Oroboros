# A function the host keeps fills a table

*2027-01-01. [ADR 0199](../../docs/decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md) item 2 on every target, and an entry where it stands. The program is [without.oro](../../examples/os/without.oro).*

```oro
var words := array { "" : _ ∈ 0..most - 1 }
var n := 0
flag.Func("not", "a word; a line that holds it is left out", fn(s) {
    if n < most { words[n] := go.text(s); n := n + 1; 'none } else { 'some(errors.New("32 words are the most")) }
})
```

On Go and in the browser a table was no state of a function the host keeps, so a flag given several times, or a list of what was clicked, could not be gathered. On Windows a window's state held one, and a store of one entry read the whole table and wrote it back.

## The algebra

The place is static storage, one for the run. A table of constant length N there is N cells, and four operations serve every target:

- the whole read, which is a copy, and the whole written, which owes `len(t) == N`;
- an entry read, `at(i)`, and an entry written, `put(i, v)`, each owing `0 <= i < N`.

They are McCarthy's `select` and `store` on a cell. So `select(store(t, i, v), i) = v`: two reads of one entry with no host call and no store between are one value, and a store at `i` leaves nothing known of the entry at `j`, which may be the same. This is what proves `if hits[k] < 100 { hits[k] := hits[k] + 1 }`.

**The set of a place is the one it is lent at.** That was read only off a call inside the kept function. A definition that is lent a place, and writes the kept function in its own body, says it as well, `fn on(f, s ∈ S inout) () { … fn(x) { s.a := … } }`, and was refused as "lent nowhere". Its parameter's set is now the slot's, for a record, a number and a table alike, and every later write owes it.

**Under a lock** (ADR 0267) a table may be the state of a step. The step has a copy and stores it once at its end, because a step that fails leaves its state as it was.

## What was found on the way

| | |
|---|---|
| `t[0] := { t := …; 3 }` lost what the right side wrote, on every target | a wrong answer, [storeplace](storeplace-2027-01-01.md) |
| `where len(s.name) == 4` over a static table was "not decided", on Windows too | a claim now reads the table and makes no copy of it |
| a place lent by the definition around the function was "lent nowhere" | its set is read |
| a call lent a shared table was refused, and told to lend it to a definition | it is a step |
| the length of a table was known after the one loop that fills it, and after no other | [storedlen](storedlen-2027-01-01.md) |

## Checked

`TestAKeptFunctionFillsATable` (Go, and a page under Node), `TestAnEntryOfAStatesTableCopiesNone`, `TestWithoutLeavesLinesOut`, and `TestAStepIsLentATable`, a server whose 20 clients at once are given 1 to 2,000, each once, out of a table's entry. Windows by `TestAWindowsTableIsWrittenByElement` and `TestAWindowKeepsATable`. Each rule is planted: `PlantEntryReadAtEach`, `PlantEnclosingLendUnread`, `PlantTableNoStep`, `PlantEntryByTheWhole`.

## Paid and bought

| | |
|---|---|
| bought | a kept function's state may hold a table on every target; an entry costs one load or store where it cost two copies of N |
| refusals | four forms now run; the message that lists what such a place may hold names tables |
| emitted text of the corpus | none by this; what the lengths changed is in [storedlen](storedlen-2027-01-01.md) |
| compiler | +370 −20 lines |
| language | no word; spec/callbacks.md |
| a rule made less general | none |
| compile time | not measured; the work is done only where a function is kept |

## Not built

- A table of records in such a place, and a table whose length is the run's.
- A step over a table copies it twice, once more than it must; and a step that cannot fail needs no copy at all. Nothing says yet that a step cannot fail.
