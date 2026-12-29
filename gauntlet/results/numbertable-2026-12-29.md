# A table of numbers, and a sheet's rows as records (2026-12-29)

Two things of the library asked it: a sheet of prices read by its record, and JSON's array of them. Both were refused, "a number of N in a table, a map or a cell is not built".

```oro
set Spent = record { Date ∈ String, Amount ∈ D(2, -10^9..10^9), Note ∈ Option(String) }

case csv.records(Spent, t) { result.'ok(rows) -> rows[0].Amount; result.'err(e) -> csv.lacks(e) }   // `row 2: Amount cannot be "1.255"`
csv.of(Spent, rows)                                                                                  // the rows as a sheet, their names first
```

## What it is

- [ADR 0318](../../docs/decisions/0318-a-table-of-numbers-has-one-denominator.md): a table of numbers is the table of numerators over one denominator, the least fixed point of the laws that a number's is, with an equation for each
  two names of one storage. All in `ir/numbers.go` and `ir/numclaim.go`; what comes after them sees a table of integers.
- `csv.records` and `csv.of` go by the cases of a set (ADR 0317): the first row names the columns, a field is found by its name, a column no field names is passed over, and only an `Option`'s may be missing.
  `records` of the table of `of(S, rows)` is the rows, but that an `Option(String)`'s empty text is read as `'none`.

## What failed first

1. **A stored value was equated with its table**, as two tables are, so whatever a store read was made finer too. Right, and larger numerators than needed. The planted fault that stores a numerator at its own scale
   saw nothing, which is how it was found.
2. **A rounding whose operand is what it stored a turn before** was not decided: `b[i] := round(D(3, 0..1000), b[i] ÷ (i + 1))`. Each rounding is now taken to be in its set while all are decided: the first to fail in a run would
   fail of operands no failure had touched.
3. **A definition named `cell` or `prod`** refused every header of its module with an `inout` number or a pair, "its header names cell, a value, as a set": the reader's own words for them. `buffer` had been excepted; now all of the
   language's formers are, by the one list. In main too.
4. **A table of one-field records under a tag** was refused, `Array(String)` for `Array(record { name ∈ String })`: its one column was claimed at the record's set. In main too.
5. **`next/csv`'s `cell`** was refused with its three tests in one `&&`, so it was opened at every call: `records` took more than 200 s to compile. With two nested `if`s, 23 s for one field and 51 s for seven, from an empty store and
   beside other work. Why the `&&` hides it is not found ([not-built](../../docs/decisions/not-built.md) §7).

## Paid and bought

| | |
|---|---|
| bought | tables of decimals and of quotients, on four targets; a sheet's rows as records |
| refusals changed | a table of numbers accepted; roundings of what was stored; two correct programs of items 3 and 4 |
| rules made less general | none |
| emitted text of what stood before | every program of the corpus on Go, the browser and windows the same but those that use the heap (another library function) and `text/expenses` on windows, where a function that puts a text it is given in many places of a table now counts each of them ([lentagain](lentagain-2026-12-29.md)) |
| compile time | a program without numbers of N pays a look at its values' types; `csv.records` as above, which is dear |
| tests | `TestATableOfNumbers` (12 programs, 4 faults), `TestATableOfOneFieldRecords`, `TestASheetsRowsAreRecords`, a longer `TestASetOfTheLanguagesIsNoDefinitions` |

## Not built

A map's values, and a cell a host writes; a body with such a table in its header compiled once (it is opened at each call, as one with a number is).
