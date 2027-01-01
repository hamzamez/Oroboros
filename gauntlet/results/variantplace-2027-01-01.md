# A place that holds a variant is lent

*2027-01-01. Found while trying the keys of [pairs](pairs-2027-01-01.md) on Go: `k ∈ Option(Key) inout` was "cell(option(held.Key)) is not a type".*

```oro
fn put(k ∈ Option(0..9) inout, n ∈ 0..9) () { k := 'some(n) }     // refused before, on every target
fn put(k inout, n ∈ 0..9) () { k := 'some(n) }                    // accepted
```

A record with an Option in it was lent too. So the place, its writes and its claim were all there; only the header could not say the set.

**Cause.** `TypeTerm` reads the sets that stand where a parameter's name cannot be meant, a variant with its arguments among them. It read the inside of a table so since finding 363, and not the inside of a place.

**Mend.** It reads that too. What a place's set owes needed nothing new:

| | |
|---|---|
| `k := 'some(n + 5)`, n in 0..9 | *the body does not establish that what it leaves in the cell it is lent is in Option(0..9); … false at: n = 5* |
| a place holding `'some(50)` lent | *put's parameter k is in Option(0..9), and is given a value outside it* |
| a place of another variant | *put's k is an Option, but Shape is required here* |

An entry point's was accepted by the first version of the mend: its rule asked the parameter's set, and the set was a place's. It asks what the place holds now.

## Checked

`TestAPlaceOfAVariantIsLent`, on Go, the browser and Windows, with six programs refused. Its fault, `PlantVariantPlaceNoSet`, was seen.

## Paid and bought

| | |
|---|---|
| bought | a variant where a place is lent, as an integer, a record, a tuple and a table were |
| compiler | 10 lines in `core` |
| emitted text, refusals | of the corpus none is expected to change, since each such header was refused; asked by the next emission step |
| compile time | not measured |
| not built | an entry point's place that is no table has two meanings today: a record's is answered leaf by leaf, an integer's refused in words no program wrote (not-built.md) |
